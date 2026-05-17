import {
  render,
  screen,
  fireEvent,
  waitFor,
  act,
} from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

import api, {
  resetApiMock,
  mockGetImplementation,
  mockPostOnce,
  mockPostErrorOnce,
} from "./test/mocks/apiMock";
import {
  getEventSources,
  installMockEventSource,
  resetMockEventSource,
} from "./test/mocks/eventSource";

vi.mock("./components/TopSportEarners", () => ({
  default: () => <div data-testid="top-sport-leaderboard" />,
}));

import App from "./App";
import { AuthProvider } from "./context/AuthContext";

const paginate = (url, totalItems, makeItem) => {
  const parsed = new URL(url, "http://test");
  const limit = Math.max(Number(parsed.searchParams.get("limit")) || 10, 1);
  const page = Math.max(Number(parsed.searchParams.get("page")) || 0, 0);
  const start = page * limit;
  const end = start + limit;
  const items = Array.from({ length: totalItems }, (_, i) =>
    makeItem(i, parsed.searchParams),
  );
  return {
    events: items.slice(start, end),
    hasMore: end < items.length,
  };
};

const defaultGet = (url) => {
  if (url === "/profile" || url === "/session")
    return Promise.reject(new Error("not logged in"));
  if (url.startsWith("/active-events"))
    return Promise.resolve({
      data: paginate(url, 15, (i) => ({
        id: i + 1,
        event: i === 0 ? "Test Event" : `Test Event ${i + 1}`,
        description: "desc",
        endTime: Date.now() + 60_000,
        sideA: "A",
        sideB: "B",
        pools: [
          { side: "A", amount: 0 },
          { side: "B", amount: 0 },
        ],
      })),
    });
  if (url.startsWith("/upcoming-events"))
    return Promise.resolve({
      data: paginate(url, 1, () => ({
        id: 2,
        event: "Future Event",
        startTime: Date.now() + 120_000,
        endTime: Date.now() + 180_000,
      })),
    });
  if (url.startsWith("/previous-events"))
    return Promise.resolve({
      data: paginate(url, 15, (i) => ({
        id: i + 1,
        event: `Past Event ${i + 1}`,
        endTime: Date.now() - 60_000,
        winner: "",
        pools: [
          { side: "A", amount: 10 },
          { side: "B", amount: 20 },
        ],
      })),
    });
  return Promise.resolve({ data: {} });
};

const findSource = (predicate) =>
  getEventSources().find((source) =>
    typeof predicate === "function"
      ? predicate(source.url)
      : source.url === predicate,
  );

const waitForSource = async (predicate) => {
  let source;
  await waitFor(() => {
    source = findSource(predicate);
    if (!source) {
      throw new Error("source not ready");
    }
  });
  return source;
};

const waitForHandler = async (source) => {
  await waitFor(() => {
    if (typeof source.onmessage !== "function") {
      throw new Error("handler not ready");
    }
  });
};

const sendSSE = async (predicate, payload) => {
  const source = await waitForSource(predicate);
  await waitForHandler(source);
  await act(async () => {
    source.onmessage({ data: JSON.stringify(payload) });
    await Promise.resolve();
  });
};

const loggedInGet = (url) => {
  if (url === "/profile" || url === "/session")
    return Promise.resolve({ data: { username: "john", balance: 100 } });
  return defaultGet(url);
};

const selectPoolsEvent = async (eventName = "Test Event") => {
  fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
  fireEvent.click(await screen.findByText(eventName));
};

const renderApp = (props = {}) =>
  render(
    <MemoryRouter>
      <AuthProvider>
        <App sport="nfl" {...props} />
      </AuthProvider>
    </MemoryRouter>,
  );

beforeEach(() => {
  mockGetImplementation(defaultGet);
  installMockEventSource();
});

afterEach(() => {
  resetApiMock();
  resetMockEventSource();
  document.cookie = "csrf_token=;expires=Thu, 01 Jan 1970 00:00:00 GMT;";
});

describe("App", () => {
  it("shows market selector initially", () => {
    renderApp();
    expect(
      screen.getByRole("link", { name: /support@win-fluence\.com/i }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Choose your Market/i)).toBeInTheDocument();
  });

  it("loads event and pool data", async () => {
    renderApp();
    await selectPoolsEvent();
    expect(await screen.findByText("Test Event")).toBeInTheDocument();
    expect(screen.getAllByText("desc")[0]).toBeInTheDocument();
    expect(screen.getByText(/Current Pool: \$0/)).toBeInTheDocument();
    expect(screen.queryByText(/My Position/i)).not.toBeInTheDocument();
  });

  it("shows my bets when logged in", async () => {
    mockGetImplementation((url) => {
      if (url === "/profile" || url === "/session")
        return Promise.resolve({ data: { username: "bob", balance: 50 } });
      return defaultGet(url);
    });
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    await sendSSE((url) => url.includes("/mybets"), {
      bets: [
        {
          id: 1,
          side: "A",
          amount: 20,
          payout: 30,
        },
      ],
    });
    expect(await screen.findByText(/My Position/i)).toBeInTheDocument();
    expect(
      await screen.findByText(/A - \$20 → To win: \$10/i),
    ).toBeInTheDocument();
  });

  it("hides TopSportEarners in profile view", async () => {
    mockGetImplementation(loggedInGet);
    document.cookie = "csrf_token=token";
    renderApp();
    expect(screen.getByTestId("top-sport-leaderboard")).toBeInTheDocument();
    const profileButton = await screen.findByRole("button", {
      name: /Profile/i,
    });
    fireEvent.click(profileButton);
    expect(
      screen.queryByTestId("top-sport-leaderboard"),
    ).not.toBeInTheDocument();
  });

  it("shows final pool when displaying most recent event", async () => {
    const pastEvent = {
      id: 1,
      event: "Past Event",
      description: "desc",
      endTime: Date.now() - 60_000,
      sideA: "A",
      sideB: "B",
      market: "parimutuel",
    };
    renderApp({ initialSelectedEvent: pastEvent });
    expect(await screen.findByText("Past Event")).toBeInTheDocument();
    expect(screen.getByText(/Final Pool: \$0/)).toBeInTheDocument();
  });

  it("shows message when no active events are available", async () => {
    mockGetImplementation((url) => {
      if (url.startsWith("/active-events")) {
        return Promise.resolve({ data: { events: [], hasMore: false } });
      }
      return defaultGet(url);
    });
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
    expect(await screen.findByText(/No active events/i)).toBeInTheDocument();
  });

  it("shows login requirement message when placing a bet while logged out", async () => {
    renderApp();
    await selectPoolsEvent();
    fireEvent.click(screen.getByText("Bet on A"));
    expect(
      await screen.findByText("You must log in to place a bet."),
    ).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });

  it("keeps login button visible after multiple messages", async () => {
    renderApp();
    await selectPoolsEvent();
    const betBtn = screen.getByText("Bet on A");

    fireEvent.click(betBtn);
    await screen.findByText("You must log in to place a bet.");

    fireEvent.click(betBtn);
    await screen.findByText("You must log in to place a bet.");

    const loginButton = screen.getAllByRole("button", { name: "Sign In" })[0];
    expect(loginButton).toBeVisible();
  });

  it("shows error for invalid bet amounts", async () => {
    mockGetImplementation(loggedInGet);
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    const input = screen.getByLabelText("Enter your wager");
    fireEvent.change(input, { target: { value: "1.5" } });
    expect(
      await screen.findByText("Please enter a valid whole dollar amount"),
    ).toBeInTheDocument();
    fireEvent.change(input, { target: { value: "0" } });
    fireEvent.click(screen.getByText("Bet on A"));
    expect(
      await screen.findByText(
        "Please enter a valid whole dollar amount greater than 0",
      ),
    ).toBeInTheDocument();
    expect(api.post).not.toHaveBeenCalled();
  });

  it("places bet successfully and displays confirmation", async () => {
    mockGetImplementation(loggedInGet);
    mockPostOnce({ data: { success: true } });
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    fireEvent.click(screen.getByText("Bet on A"));
    expect(api.post).toHaveBeenCalledWith("/bet?eventId=1", {
      side: "A",
      amount: 10,
    });
    expect(
      await screen.findByText("Bet placed on A for $10"),
    ).toBeInTheDocument();
  });

  it("shows error when bet placement fails", async () => {
    mockGetImplementation(loggedInGet);
    mockPostErrorOnce({
      response: { data: { error: "Insufficient funds" } },
    });
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    fireEvent.click(screen.getByText("Bet on A"));
    expect(api.post).toHaveBeenCalledWith("/bet?eventId=1", {
      side: "A",
      amount: 10,
    });
    expect(await screen.findByText("Insufficient funds")).toBeInTheDocument();
  });

  it("does not place a bet when the selected event has no id", async () => {
    mockGetImplementation(loggedInGet);
    document.cookie = "csrf_token=token";
    const eventWithoutId = {
      event: "Test Event",
      description: "desc",
      endTime: Date.now() + 60_000,
      sideA: "A",
      sideB: "B",
      market: "parimutuel",
    };
    renderApp({ initialSelectedEvent: eventWithoutId });
    await screen.findByText("Test Event");
    fireEvent.click(screen.getByText("Bet on A"));
    expect(api.post).not.toHaveBeenCalled();
    expect(await screen.findByText("No event selected for betting")).toBeInTheDocument();
  });

  it("renders navigation buttons", async () => {
    renderApp();
    expect(
      await screen.findByRole("button", { name: /Previous Events/i }),
    ).toBeInTheDocument();
    expect(
      await screen.findByRole("button", { name: /Active Events/i }),
    ).toBeInTheDocument();
    expect(
      await screen.findByRole("button", { name: /Upcoming Events/i }),
    ).toBeInTheDocument();
  });

  it("shows active events list and selects event", async () => {
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
    expect(await screen.findByText("Test Event")).toBeInTheDocument();
    fireEvent.click(screen.getByText("Test Event"));
    expect(await screen.findByText(/Bet on A/i)).toBeInTheDocument();
  });

  it("paginates active events list", async () => {
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
    expect(await screen.findByText("Test Event")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(10);
    fireEvent.click(screen.getByLabelText("next page"));
    expect(await screen.findByText("Test Event 11")).toBeInTheDocument();
    fireEvent.click(screen.getByLabelText("previous page"));
    expect(await screen.findByText("Test Event")).toBeInTheDocument();
  });

  it("shows previous events when Previous Events button is clicked", async () => {
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
    fireEvent.click(
      await screen.findByRole("button", { name: /Previous Events/i }),
    );
    expect(await screen.findByText("Past Event 1")).toBeInTheDocument();
    expect(screen.getAllByRole("listitem")).toHaveLength(10);
    fireEvent.click(screen.getByLabelText("next page"));
    expect(await screen.findByText("Past Event 11")).toBeInTheDocument();
    fireEvent.click(screen.getByText("Past Event 11"));
    expect(await screen.findByText(/Winner: TBD/)).toBeInTheDocument();
  });

  it("shows upcoming events when Upcoming Events button is clicked", async () => {
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: /Pools/i }));
    fireEvent.click(
      await screen.findByRole("button", { name: /Upcoming Events/i }),
    );
    expect(await screen.findByText("Future Event")).toBeInTheDocument();
  });

  it("attaches CSRF token to modifying requests", async () => {
    mockGetImplementation(loggedInGet);
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    await sendSSE((url) => url.includes("/mybets"), { bets: [] });
    await screen.findByText(/My Position/i);
    await waitFor(() =>
      expect(api.interceptors.request.use).toHaveBeenCalled(),
    );
    const interceptor = api.interceptors.request.use.mock.calls.at(-1)[0];
    const config = interceptor({ method: "post", headers: {} });
    expect(config.headers["X-CSRF-Token"]).toBe("token");
  });

  it("does not attach CSRF token to safe requests", async () => {
    mockGetImplementation(loggedInGet);
    document.cookie = "csrf_token=token";
    renderApp();
    await selectPoolsEvent();
    await sendSSE((url) => url.includes("/mybets"), { bets: [] });
    await screen.findByText(/My Position/i);
    await waitFor(() =>
      expect(api.interceptors.request.use).toHaveBeenCalled(),
    );
    const interceptor = api.interceptors.request.use.mock.calls.at(-1)[0];
    const config = interceptor({ method: "get", headers: {} });
    expect(config.headers["X-CSRF-Token"]).toBeUndefined();
  });
});

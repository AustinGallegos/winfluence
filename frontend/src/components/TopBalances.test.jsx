import { screen, waitFor, fireEvent, act } from "@testing-library/react";
import { describe, it, expect, afterEach } from "vitest";
import api, { resetApiMock, mockGetOnce, mockGetImplementation } from "../test/mocks/apiMock";
import { renderWithProviders } from "../test/renderWithProviders";
import TopBalances from "./TopBalances";

afterEach(() => {
  resetApiMock();
});

describe("TopBalances", () => {
  it("renders leaderboard without rank when logged out", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", balance: 100 },
          { username: "bob", balance: 80 },
        ],
      },
    });
    renderWithProviders(<TopBalances />);
    expect(await screen.findByText("Top Bankrolls")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("$100")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
    expect(api.get).toHaveBeenCalledWith("/top-balances", {
      params: { page: 0, limit: 10 },
    });
  });

  it("shows your rank when provided and logged in", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", balance: 100 }],
        yourRank: 3,
        yourBalance: 500,
      },
    });
    renderWithProviders(<TopBalances />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });
    expect(await screen.findByText("Top Bankrolls")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText('#3 · $500')).toBeInTheDocument();
  });

  it("does not show your rank if not provided", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", balance: 100 }],
      },
    });
    renderWithProviders(<TopBalances />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });
    expect(await screen.findByText("Top Bankrolls")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });
    renderWithProviders(<TopBalances />);
    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top Bankrolls")).toBeNull();
  });

  it("formats negative balances with minus before dollar", async () => {
    mockGetOnce({
      data: { leaders: [{ username: "alice", balance: -50 }] },
    });
    renderWithProviders(<TopBalances />);
    expect(await screen.findByText("Top Bankrolls")).toBeInTheDocument();
    expect(screen.getByText("-$50")).toBeInTheDocument();
  });

  it("keeps ranks aligned with displayed data while loading next page", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    renderWithProviders(<TopBalances />);

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({ params: { page: 0, limit: 10 } });

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [
            { username: "alice", balance: 100 },
            { username: "bob", balance: 80 },
          ],
          hasMore: true,
        },
      });
    });

    expect(await screen.findByText("Top Bankrolls")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("$100")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-balances", {
      params: { page: 1, limit: 10 },
    });

    // While the request is in-flight, the displayed ranks remain on the previous page
    expect(screen.getByText("#1")).toBeInTheDocument();
    expect(screen.queryByText("#11")).toBeNull();
    expect(screen.getByText("alice")).toBeInTheDocument();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [
            { username: "carol", balance: 60 },
            { username: "dave", balance: 55 },
          ],
          hasMore: false,
        },
      });
    });

    await waitFor(() => expect(screen.getByText("#11")).toBeInTheDocument());
    expect(screen.getByText("carol")).toBeInTheDocument();
    expect(screen.queryByText("alice")).toBeNull();
  });
});

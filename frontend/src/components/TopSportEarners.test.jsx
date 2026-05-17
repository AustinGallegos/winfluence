import { render, screen, waitFor, fireEvent, act } from "@testing-library/react";
import { describe, it, expect, afterEach } from "vitest";

import api, {
  resetApiMock,
  mockGetOnce,
  mockGetErrorOnce,
  mockGetImplementation,
} from "../test/mocks/apiMock";
import { renderWithProviders } from "../test/renderWithProviders";
import TopSportEarners from "./TopSportEarners";

afterEach(() => {
  resetApiMock();
});

describe("TopSportEarners", () => {
  it("renders leaderboard and your rank when data available", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", earnings: 100 },
          { username: "bob", earnings: 80 },
        ],
        yourRank: 5,
        yourEarnings: 50,
      },
    });

    renderWithProviders(<TopSportEarners sport="nfl" />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });

    expect(await screen.findByText("Top NFL Earners")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("$100")).toBeInTheDocument();
    expect(screen.getByText("bob")).toBeInTheDocument();
    expect(screen.getByText("$80")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText('#5 · $50')).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/top-sport-earners", {
      params: { sport: "nfl", page: 0, limit: 10 },
    });
  });

  it("shows error message on fetch failure", async () => {
    mockGetErrorOnce(new Error("fail"));
    renderWithProviders(<TopSportEarners sport="nfl" />);

    expect(await screen.findByText("Top NFL Earners")).toBeInTheDocument();
    expect(screen.getByText("Unable to load top earners.")).toBeInTheDocument();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });

    renderWithProviders(<TopSportEarners sport="nfl" />);

    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top NFL Earners")).toBeNull();
  });

  it("formats negative earnings with minus before dollar", async () => {
    mockGetOnce({
      data: { leaders: [{ username: "alice", earnings: -50 }] },
    });

    renderWithProviders(<TopSportEarners sport="nfl" />);

    expect(await screen.findByText("Top NFL Earners")).toBeInTheDocument();
    expect(screen.getByText("-$50")).toBeInTheDocument();
  });

  it("keeps ranks aligned with displayed earnings during pagination", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    renderWithProviders(<TopSportEarners sport="nfl" />);

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({
      params: { sport: "nfl", page: 0, limit: 10 },
    });

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [
            { username: "alice", earnings: 100 },
            { username: "bob", earnings: 80 },
          ],
          hasMore: true,
        },
      });
    });

    expect(await screen.findByText("Top NFL Earners")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-sport-earners", {
      params: { sport: "nfl", page: 1, limit: 10 },
    });

    expect(screen.getByText("#1")).toBeInTheDocument();
    expect(screen.queryByText("#11")).toBeNull();
    expect(screen.getByText("alice")).toBeInTheDocument();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [
            { username: "carol", earnings: 60 },
            { username: "dave", earnings: 50 },
          ],
          hasMore: false,
        },
      });
    });

    await waitFor(() => expect(screen.getByText("#11")).toBeInTheDocument());
    expect(screen.getByText("carol")).toBeInTheDocument();
  });
});

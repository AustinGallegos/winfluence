import {
  render,
  screen,
  waitFor,
  fireEvent,
  act,
} from "@testing-library/react";
import { describe, it, expect, afterEach } from "vitest";

import api, {
  resetApiMock,
  mockGetOnce,
  mockGetErrorOnce,
  mockGetImplementation,
} from "../test/mocks/apiMock";
import { renderWithProviders } from "../test/renderWithProviders";
import TopSportWins from "./TopSportWins";

afterEach(() => {
  resetApiMock();
});

describe("TopSportWins", () => {
  it("renders leaderboard and your rank when data available", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", wins: 12 },
          { username: "bob", wins: 10 },
        ],
        yourRank: 5,
        yourWins: 20,
      },
    });

    renderWithProviders(<TopSportWins sport="nba" />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });

    expect(await screen.findByText("Top NBA Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("12 Wins")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText("#5 · 20 Wins")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/top-sport-wins", {
      params: { sport: "nba", page: 0, limit: 10 },
    });
  });

  it("shows error message on fetch failure", async () => {
    mockGetErrorOnce(new Error("fail"));

    renderWithProviders(<TopSportWins sport="nba" />);

    expect(await screen.findByText("Top NBA Wins")).toBeInTheDocument();
    expect(screen.getByText("Unable to load top wins.")).toBeInTheDocument();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });

    renderWithProviders(<TopSportWins sport="nba" />);

    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top NBA Wins")).toBeNull();
  });

  it("keeps ranks aligned with displayed data during pagination", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    renderWithProviders(<TopSportWins sport="nba" />);

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({
      params: { sport: "nba", page: 0, limit: 10 },
    });

    act(() => {
      requests[0].resolve({
        data: {
          leaders: [
            { username: "alice", wins: 12 },
            { username: "bob", wins: 10 },
          ],
          hasMore: true,
        },
      });
    });

    expect(await screen.findByText("Top NBA Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-sport-wins", {
      params: { sport: "nba", page: 1, limit: 10 },
    });

    expect(screen.getByText("#1")).toBeInTheDocument();
    expect(screen.queryByText("#11")).toBeNull();
    expect(screen.getByText("alice")).toBeInTheDocument();

    act(() => {
      requests[1].resolve({
        data: {
          leaders: [
            { username: "carol", wins: 8 },
            { username: "dave", wins: 7 },
          ],
          hasMore: false,
        },
      });
    });

    await waitFor(() => expect(screen.getByText("#11")).toBeInTheDocument());
    expect(screen.getByText("carol")).toBeInTheDocument();
  });
});

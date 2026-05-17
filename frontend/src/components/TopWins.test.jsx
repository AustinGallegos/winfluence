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
import TopWins from "./TopWins";

afterEach(() => {
  resetApiMock();
});

describe("TopWins", () => {
  it("renders leaderboard without rank when logged out", async () => {
    mockGetOnce({
      data: {
        leaders: [
          { username: "alice", wins: 12 },
          { username: "bob", wins: 10 },
        ],
      },
    });

    renderWithProviders(<TopWins />);

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("12 Wins")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
    expect(api.get).toHaveBeenCalledWith("/top-wins", {
      params: { page: 0, limit: 10 },
    });
  });

  it("shows your rank when provided and logged in", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", wins: 12 }],
        yourRank: 3,
        yourWins: 25,
      },
    });

    renderWithProviders(<TopWins />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("Your Rank")).toBeInTheDocument();
    expect(screen.getByText("#3 · 25 Wins")).toBeInTheDocument();
  });

  it("does not show your rank if not provided", async () => {
    mockGetOnce({
      data: {
        leaders: [{ username: "alice", wins: 12 }],
      },
    });

    renderWithProviders(<TopWins />, {
      authState: { username: "alice", csrfToken: "tok", balance: 100 },
    });

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.queryByText("Your Rank")).toBeNull();
  });

  it("returns null when no leaders", async () => {
    mockGetOnce({ data: { leaders: [] } });
    renderWithProviders(<TopWins />);

    await waitFor(() => expect(api.get).toHaveBeenCalled());
    expect(screen.queryByText("Top Wins")).toBeNull();
  });

  it("shows error message on fetch failure", async () => {
    mockGetErrorOnce(new Error("fail"));

    renderWithProviders(<TopWins />);

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("Unable to load top wins.")).toBeInTheDocument();
  });

  it("keeps ranks aligned while loading next page", async () => {
    const requests = [];
    mockGetImplementation((_url, options) =>
      new Promise((resolve) => {
        requests.push({ resolve, options });
      })
    );

    renderWithProviders(<TopWins />);

    await waitFor(() => expect(requests.length).toBe(1));
    expect(requests[0].options).toEqual({ params: { page: 0, limit: 10 } });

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

    expect(await screen.findByText("Top Wins")).toBeInTheDocument();
    expect(screen.getByText("alice")).toBeInTheDocument();
    expect(screen.getByText("#1")).toBeInTheDocument();

    const nextButton = await screen.findByRole("button", { name: /next page/i });
    fireEvent.click(nextButton);

    await waitFor(() => expect(requests.length).toBe(2));
    expect(api.get).toHaveBeenNthCalledWith(2, "/top-wins", {
      params: { page: 1, limit: 10 },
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

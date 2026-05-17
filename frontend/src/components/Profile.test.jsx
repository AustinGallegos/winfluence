import { render, screen, fireEvent, act } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

import api, {
  resetApiMock,
  mockGetOnce,
  mockGetErrorOnce,
  mockPostOnce,
  mockGetImplementation,
} from "../test/mocks/apiMock";
import { renderWithProviders } from "../test/renderWithProviders";
import Profile from "./Profile";

afterEach(() => {
  resetApiMock();
});

describe("Profile", () => {
  it("fetches and displays profile data", async () => {
    mockGetOnce({
      data: { username: "alice", email: "alice@example.com", balance: 50 },
    });
    renderWithProviders(<Profile />);
    expect(screen.getByText(/Loading profile/)).toBeInTheDocument();
    expect(await screen.findByText("Profile")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/profile");
    expect(
      screen.getByRole("button", { name: "Info" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Active Bets" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Ledger" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Change Username" }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Change Password" }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Username:/)).toBeInTheDocument();
    expect(screen.getByText("alice@example.com")).toBeInTheDocument();
    expect(screen.getByText("$50")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Ledger" }));
    expect(screen.queryByText(/Username:/)).not.toBeInTheDocument();
  });

  it("shows error message on failure", async () => {
    mockGetErrorOnce(new Error("fail"));
    renderWithProviders(<Profile />);
    expect(
      await screen.findByText("Failed to load profile"),
    ).toBeInTheDocument();
  });

  it("loads active bet events and handles selection", async () => {
    mockGetImplementation((url) => {
      if (url === "/profile") {
        return Promise.resolve({
          data: { username: "alice", email: "alice@example.com", balance: 50 },
        });
      }
      if (url === "/active-bet-events") {
        return Promise.resolve({
          data: {
            events: [
              {
                id: 1,
                event: "Event 1",
                description: "desc",
                endTime: Date.now() + 60000,
                pools: [
                  { side: "A", amount: 10 },
                  { side: "B", amount: 20 },
                ],
              },
            ],
          },
        });
      }
      if (url === "/session") {
        return Promise.resolve({ data: { user: { balance: 50 } } });
      }
      return Promise.resolve({ data: {} });
    });
    const onSelect = vi.fn();
    renderWithProviders(<Profile onSelect={onSelect} />);
    expect(await screen.findByText("Profile")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Active Bets" }));
    expect(await screen.findByText(/Event 1/)).toBeInTheDocument();
    fireEvent.click(screen.getByText(/Event 1/));
    expect(onSelect).toHaveBeenCalled();
  });

  it("allows updating the username", async () => {
    mockGetOnce({
      data: { username: "alice", email: "alice@example.com", balance: 50 },
    });
    mockPostOnce({});

    renderWithProviders(<Profile />, {
      authState: {
        username: "alice",
        email: "alice@example.com",
        balance: 50,
        csrfToken: "token",
      },
    });

    expect(await screen.findByText("Profile")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Change Username" }));
    const input = screen.getByPlaceholderText("New Username");
    expect(input.value).toBe("alice");
    fireEvent.change(input, { target: { value: "bob" } });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: /submit/i }));
    });

    expect(api.post).toHaveBeenCalledWith("/change-username", { username: "bob" });
    expect(screen.getByText("Username updated.")).toBeInTheDocument();
    expect(
      screen.getByText((_, element) => element.textContent === "Username: bob"),
    ).toBeInTheDocument();
  });
});

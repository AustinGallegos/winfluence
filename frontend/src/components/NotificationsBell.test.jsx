import { render, screen, fireEvent, within } from "@testing-library/react";
import { beforeEach, afterEach, describe, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import api, { resetApiMock } from "../test/mocks/apiMock";
import { LocationTracker } from "../test/router";
import NotificationsBell from "./NotificationsBell.jsx";

vi.mock("../hooks/useNotifications", () => ({
  default: vi.fn(),
}));

import useNotifications from "../hooks/useNotifications";

const notification = {
  event_id: 44,
  bet_ids: [9],
  result: "win",
  net_amount: 1200,
  seen: false,
  created_at: "2024-01-01T00:00:00.000Z",
  updated_at: "2024-01-01T00:10:00.000Z",
  event: {
    name: "Grand Final",
    sport: "nba",
    end_time: "2024-01-01T02:00:00.000Z",
    side_a: "East",
    side_b: "West",
  },
};

const setup = () =>
  {
    const locationSpy = vi.fn();
    return {
      locationSpy,
      ...render(
    <MemoryRouter initialEntries={["/"]}>
      <LocationTracker onChange={locationSpy} />
      <NotificationsBell loggedIn />
    </MemoryRouter>
      ),
    };
  };

beforeEach(() => {
  useNotifications.mockReturnValue({
    items: [notification],
    hasUnread: true,
    error: null,
  });
});

afterEach(() => {
  resetApiMock();
  useNotifications.mockReset();
});

describe("NotificationsBell", () => {
  it("shows notifications and navigates on selection", () => {
    const { locationSpy } = setup();

    const toggle = screen.getByRole("button", { name: /notifications/i });
    fireEvent.click(toggle);

    const dropdown = screen.getByRole("dialog", { name: /notifications list/i });
    expect(within(dropdown).getByText("Grand Final")).toBeInTheDocument();

    const itemButton = within(dropdown).getByRole("button", { name: /grand final/i });
    fireEvent.click(itemButton);

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        pathname: "/sport/nba",
        state: expect.objectContaining({
          selectedEvent: expect.objectContaining({
            id: notification.event_id,
            event: notification.event.name,
            sideA: notification.event.side_a,
          }),
        }),
      }),
    );
  });

  it("dismisses notifications without navigating", async () => {
    api.post.mockResolvedValue({});
    const { locationSpy } = setup();

    const toggle = screen.getByRole("button", { name: /notifications/i });
    fireEvent.click(toggle);

    const dropdown = screen.getByRole("dialog", { name: /notifications list/i });
    const dismissButton = within(dropdown).getByRole("button", { name: /dismiss notification/i });
    fireEvent.click(dismissButton);

    expect(api.post).toHaveBeenCalledWith("/notifications/44/dismiss", { bet_ids: [9] });
    expect(locationSpy).toHaveBeenCalledTimes(1);
  });

  it("shows an error message when the hook reports an error", () => {
    useNotifications.mockReturnValue({ items: [], hasUnread: false, error: new Error("boom") });
    setup();

    fireEvent.click(screen.getByRole("button", { name: /notifications/i }));
    expect(screen.getByText(/failed to load notifications/i)).toBeInTheDocument();
  });
});

import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

import { resetApiMock, mockGetOnce } from "../test/mocks/apiMock";
import CurrentEvents from "./CurrentEvents";
import { AuthProvider } from "../context/AuthContext";

const events = [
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
];

afterEach(() => {
  resetApiMock();
});

describe("CurrentEvents", () => {
  it("renders events and handles click", async () => {
    mockGetOnce({ data: { events } });
    const onSelect = vi.fn();
    render(
      <AuthProvider>
        <CurrentEvents sport="nfl" onSelect={onSelect} />
      </AuthProvider>,
    );
    expect(await screen.findByText(/Event 1/)).toBeInTheDocument();
    fireEvent.click(screen.getByText(/Event 1/));
    expect(onSelect).toHaveBeenCalled();
  });

  it("shows message when no events", async () => {
    mockGetOnce({ data: { events: [] } });
    render(
      <AuthProvider>
        <CurrentEvents sport="nfl" onSelect={() => {}} />
      </AuthProvider>,
    );
    expect(await screen.findByText(/No active events/)).toBeInTheDocument();
  });
});

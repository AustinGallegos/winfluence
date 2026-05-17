import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach, vi } from "vitest";

import { resetApiMock, mockGetOnce } from "../test/mocks/apiMock";
import ActiveBetEvents from "./ActiveBetEvents";
import { AuthProvider } from "../context/AuthContext";

const events = [
  {
    id: 1,
    event: "Event 1",
    description: "desc",
    endTime: Date.now() + 60000,
    sport: "nfl",
    pools: [
      { side: "A", amount: 10 },
      { side: "B", amount: 20 },
    ],
  },
];

afterEach(() => {
  resetApiMock();
});

describe("ActiveBetEvents", () => {
  it("renders events and handles click", async () => {
    mockGetOnce({ data: { events } });
    const onSelect = vi.fn();
    render(
      <AuthProvider>
        <ActiveBetEvents onSelect={onSelect} />
      </AuthProvider>,
    );
    expect(await screen.findByText(/Event 1/)).toBeInTheDocument();
    expect(await screen.findByText(/Ends In/)).toBeInTheDocument();
    fireEvent.click(screen.getByText(/Event 1/));
    expect(onSelect).toHaveBeenCalledWith(
      expect.objectContaining({ id: 1 }),
      "nfl",
    );
  });

  it("shows message when no events", async () => {
    mockGetOnce({ data: { events: [] } });
    render(
      <AuthProvider>
        <ActiveBetEvents onSelect={() => {}} />
      </AuthProvider>,
    );
    expect(await screen.findByText(/No active bets/)).toBeInTheDocument();
  });

  it("shows previous event style for ended events", async () => {
    const pastEvent = {
      id: 2,
      event: "Past Event",
      description: "desc",
      endTime: Date.now() - 60000,
      pools: [
        { side: "A", amount: 10 },
        { side: "B", amount: 20 },
      ],
    };
    mockGetOnce({ data: { events: [pastEvent] } });
    render(
      <AuthProvider>
        <ActiveBetEvents onSelect={() => {}} />
      </AuthProvider>,
    );
    const endDate = await screen.findByText(/End Date/);
    expect(endDate).toBeInTheDocument();
    expect(screen.queryByText(/Ends In/)).not.toBeInTheDocument();
    const pool = await screen.findByText(/A: \$10/);
    expect(
      endDate.compareDocumentPosition(pool) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });
});

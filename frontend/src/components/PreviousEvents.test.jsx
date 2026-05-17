import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, afterEach } from "vitest";

import { resetApiMock, mockGetOnce } from "../test/mocks/apiMock";
import PreviousEvents from "./PreviousEvents";
import { AuthProvider } from "../context/AuthContext";

const events = Array.from({ length: 12 }, (_, i) => ({
  id: i + 1,
  event: `Event ${i + 1}`,
  endTime: Date.now() - i * 1000,
  pools: [
    { side: "A", amount: 100 },
    { side: "B", amount: 200 },
  ],
  winner: "A",
}));

afterEach(() => {
  resetApiMock();
});

describe("PreviousEvents", () => {
  it("renders first page and next button when more than ten events", async () => {
    mockGetOnce({
      data: { events: events.slice(0, 10), hasMore: true },
    });

    render(
      <AuthProvider>
        <PreviousEvents sport="nfl" />
      </AuthProvider>,
    );

    expect(await screen.findByText("Event 1")).toBeInTheDocument();
    expect(screen.getAllByText(/End Date:/i)).toHaveLength(10);
    expect(screen.getAllByRole("listitem")).toHaveLength(10);
    expect(screen.queryByText("Event 11")).not.toBeInTheDocument();
    expect(screen.getByLabelText("next page")).toBeInTheDocument();
    expect(screen.queryByLabelText("previous page")).not.toBeInTheDocument();
  });

  it("navigates to next and previous pages", async () => {
    mockGetOnce({
      data: { events: events.slice(0, 10), hasMore: true },
    });
    mockGetOnce({
      data: { events: events.slice(10), hasMore: false },
    });
    mockGetOnce({
      data: { events: events.slice(0, 10), hasMore: true },
    });

    render(
      <AuthProvider>
        <PreviousEvents sport="nfl" />
      </AuthProvider>,
    );

    await screen.findByText("Event 1");
    fireEvent.click(screen.getByLabelText("next page"));
    expect(await screen.findByText("Event 11")).toBeInTheDocument();
    expect(screen.queryByText("Event 1")).not.toBeInTheDocument();
    expect(screen.getByLabelText("previous page")).toBeInTheDocument();
    expect(screen.queryByLabelText("next page")).not.toBeInTheDocument();

    fireEvent.click(screen.getByLabelText("previous page"));
    expect(await screen.findByText("Event 1")).toBeInTheDocument();
  });

  it("displays message when no events", async () => {
    mockGetOnce({ data: { events: [], hasMore: false } });

    render(
      <AuthProvider>
        <PreviousEvents sport="nfl" />
      </AuthProvider>,
    );

    expect(await screen.findByText("No previous events.")).toBeInTheDocument();
  });
});

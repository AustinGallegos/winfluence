import { render, screen } from "@testing-library/react";
import { describe, it, expect, afterEach } from "vitest";

import api, { resetApiMock, mockGetOnce } from "../test/mocks/apiMock";
import Schedule from "./Schedule";
import { AuthProvider } from "../context/AuthContext";

afterEach(() => {
  resetApiMock();
});

describe("Schedule", () => {
  it("renders events returned from API", async () => {
    mockGetOnce({
      data: {
        events: [
          { id: 1, event: "Event 1", startTime: 0 },
          { id: 2, event: "Event 2", startTime: 0 },
        ],
      },
    });

    render(
      <AuthProvider>
        <Schedule sport="nfl" />
      </AuthProvider>,
    );

    expect(await screen.findByText("Event 1")).toBeInTheDocument();
    expect(screen.getByText("Event 2")).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/upcoming-events?sport=nfl");
  });

  it("displays message when no upcoming events", async () => {
    mockGetOnce({ data: { events: [] } });

    render(
      <AuthProvider>
        <Schedule sport="nfl" />
      </AuthProvider>,
    );

    expect(await screen.findByText("No upcoming events.")).toBeInTheDocument();
  });
});

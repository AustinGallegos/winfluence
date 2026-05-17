import { render, screen } from "@testing-library/react";
import { MemoryRouter, Routes, Route } from "react-router-dom";
import { describe, it, expect, afterEach, beforeEach, vi } from "vitest";

const { appMock } = vi.hoisted(() => ({
  appMock: vi.fn(({ sport, initialSelectedEvent }) => (
    <div data-testid="app" data-selected-event={initialSelectedEvent?.id ?? ""}>
      {sport}
    </div>
  )),
}));

vi.mock("./App.jsx", () => ({
  default: appMock,
}));

import SportPage from "./SportPage.jsx";

afterEach(() => {
});

describe("SportPage", () => {
  beforeEach(() => {
    appMock.mockClear();
  });

  it("passes sport param to App", () => {
    render(
      <MemoryRouter initialEntries={["/sport/nfl"]}>
        <Routes>
          <Route path="/sport/:sport" element={<SportPage />} />
        </Routes>
      </MemoryRouter>
    );

    expect(screen.getByTestId("app")).toHaveTextContent("nfl");
    expect(appMock).toHaveBeenCalledTimes(1);
    const [{ sport, initialSelectedEvent }] = appMock.mock.calls[0];
    expect(sport).toBe("nfl");
    expect(initialSelectedEvent).toBeUndefined();
  });

  it("passes the initial selected event from navigation state", () => {
    const selectedEvent = { id: "event-456", event: "Mock Event" };

    render(
      <MemoryRouter
        initialEntries={[{ pathname: "/sport/nba", state: { selectedEvent } }]}
      >
        <Routes>
          <Route path="/sport/:sport" element={<SportPage />} />
        </Routes>
      </MemoryRouter>,
    );

    expect(appMock).toHaveBeenCalledTimes(1);
    const [{ sport, initialSelectedEvent }] = appMock.mock.calls[0];
    expect(sport).toBe("nba");
    expect(initialSelectedEvent).toEqual(selectedEvent);
  });
});


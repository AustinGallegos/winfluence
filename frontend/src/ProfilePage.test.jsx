import { render, screen, fireEvent } from "@testing-library/react";
import { describe, it, expect, beforeEach, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";

const { authState, mockSelectedEvent } = vi.hoisted(() => ({
  authState: {
    loggedIn: true,
    isSessionChecked: false,
  },
  mockSelectedEvent: {
    id: "event-123",
    event: "Team A vs Team B",
    description: "A mock event",
    startTime: 1_700_000_000_000,
    endTime: 1_700_000_360_000,
    timeLeft: 5000,
    sideA: "Team A",
    sideB: "Team B",
    sideAColor: "#111111",
    sideBColor: "#222222",
    winner: null,
  },
}));

vi.mock("./context/AuthContext", () => {
  // eslint-disable-next-line no-undef
  const React = require("react");
  const AuthStateContext = React.createContext();
  function AuthProvider({ children }) {
    return (
      <AuthStateContext.Provider value={authState}>
        {children}
      </AuthStateContext.Provider>
    );
  }
  return {
    AuthProvider,
    useAuthState: () => React.useContext(AuthStateContext),
  };
});

vi.mock("./App.jsx", () => ({
  default: ({ onShowSports, onActiveBetSelect }) => (
    <div>
      <button type="button" onClick={onShowSports}>
        Back to Sports
      </button>
      <button
        type="button"
        onClick={() => onActiveBetSelect?.("nba", mockSelectedEvent)}
      >
        Select Active Bet
      </button>
    </div>
  ),
}));

import ProfilePage from "./ProfilePage.jsx";
import { AuthProvider } from "./context/AuthContext";
import { LocationTracker } from "./test/router";

describe("ProfilePage", () => {
  beforeEach(() => {
    authState.loggedIn = true;
    authState.isSessionChecked = false;
  });

  it("redirects to the home page when the session is checked and the user is logged out", () => {
    authState.isSessionChecked = true;
    authState.loggedIn = false;
    const locationSpy = vi.fn();

    render(
      <MemoryRouter initialEntries={["/profile"]}>
        <AuthProvider>
          <LocationTracker onChange={locationSpy} />
          <ProfilePage />
        </AuthProvider>
      </MemoryRouter>,
    );

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "/" }),
    );
  });

  it("navigates back to the originating path when the back to sports handler runs", () => {
    authState.isSessionChecked = true;
    authState.loggedIn = true;
    const locationSpy = vi.fn();

    render(
      <MemoryRouter
        initialEntries={[{ pathname: "/profile", state: { from: "/sports/nfl" } }]}
      >
        <AuthProvider>
          <LocationTracker onChange={locationSpy} />
          <ProfilePage />
        </AuthProvider>
      </MemoryRouter>,
    );

    fireEvent.click(screen.getByRole("button", { name: /back to sports/i }));

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({ pathname: "/sports/nfl" }),
    );
  });

  it("navigates to the selected event when an active bet is chosen", () => {
    authState.isSessionChecked = true;
    authState.loggedIn = true;
    const locationSpy = vi.fn();

    render(
      <MemoryRouter initialEntries={["/profile"]}>
        <AuthProvider>
          <LocationTracker onChange={locationSpy} />
          <ProfilePage />
        </AuthProvider>
      </MemoryRouter>,
    );

    fireEvent.click(
      screen.getByRole("button", { name: /select active bet/i }),
    );

    expect(locationSpy).toHaveBeenLastCalledWith(
      expect.objectContaining({
        pathname: "/sport/nba",
        state: expect.objectContaining({
          selectedEvent: expect.objectContaining({
            id: mockSelectedEvent.id,
            event: mockSelectedEvent.event,
            description: mockSelectedEvent.description,
            startTime: mockSelectedEvent.startTime,
            endTime: mockSelectedEvent.endTime,
            timeLeft: mockSelectedEvent.timeLeft,
            sideA: mockSelectedEvent.sideA,
            sideB: mockSelectedEvent.sideB,
            sideAColor: mockSelectedEvent.sideAColor,
            sideBColor: mockSelectedEvent.sideBColor,
            winner: mockSelectedEvent.winner,
          }),
        }),
      }),
    );
  });
});

import { useEffect, useRef, useState } from "react";
import api from "./api";
import "./App.css";
import AuthSection from "./components/AuthSection";
import PoolCard from "./components/PoolCard";
import MyBets from "./components/MyBets";
import { useAuthState, useAuthDispatch } from "./context/AuthContext";
import PreviousEvents from "./components/PreviousEvents";
import CurrentEvents from "./components/CurrentEvents";
import FutureEvents from "./components/FutureEvents";
import Profile from "./components/Profile";
import GetCreditsButton from "./components/GetCreditsButton";
import TopSportEarners from "./components/TopSportEarners.jsx";
import TopSportWins from "./components/TopSportWins.jsx";
import Logo from "./components/Logo.jsx";
import HeaderAuthButtons from "./components/HeaderAuthButtons.jsx";
import SportCarousel from "./components/SportCarousel.jsx";
import SupportFooter from "./components/SupportFooter.jsx";
import FixedOddsCard from "./components/FixedOddsCard.jsx";
import usePool from "./hooks/usePool";
import useMyBets from "./hooks/useMyBets";
import { formatTime } from "./utils/time";
import { DEFAULT_SIDE_A_COLOR, DEFAULT_SIDE_B_COLOR } from "./constants/colors";
import { SPORT_LABELS } from "./constants/sports.js";

function App({
  sport,
  onShowSports,
  onProfileNavigate,
  onActiveBetSelect,
  initialView = "currentList",
  initialSelectedEvent = null,
}) {
  const [selectedEventId, setSelectedEventId] = useState(
    () => initialSelectedEvent?.id ?? null
  );
  const [betAmount, setBetAmount] = useState("10");
  const { loggedIn } = useAuthState();
  const dispatch = useAuthDispatch();

  const [message, setMessage] = useState(null);
  const [view, setView] = useState(initialView);
  const [lastScheduleView, setLastScheduleView] = useState(
    ["previous", "currentList", "future"].includes(initialView)
      ? initialView
      : "currentList"
  );
  const messageTimeoutRef = useRef(null);

  // Market selector state (ported from the other branch)
  const [bettingMode, setBettingMode] = useState(
    initialSelectedEvent ? initialSelectedEvent.market || "parimutuel" : null
  );
  const isPoolsMode = bettingMode === "parimutuel";
  const isFixedOddsMode = bettingMode === "fixed";

  const sportLabel = sport ? SPORT_LABELS[sport] || sport.toUpperCase() : null;

  const [event, setEvent] = useState(() => initialSelectedEvent ?? null);
  const [timeLeft, setTimeLeft] = useState(() => {
    if (typeof initialSelectedEvent?.endTime === "number") {
      return Math.max(initialSelectedEvent.endTime - Date.now(), 0);
    }
    if (typeof initialSelectedEvent?.timeLeft === "number") {
      return Math.max(initialSelectedEvent.timeLeft, 0);
    }
    return null;
  });

  useEffect(() => {
    setView(initialView);
    if (!initialSelectedEvent) {
      setSelectedEventId(null);
      setEvent(null);
      setTimeLeft(null);
      setBettingMode(null);
    } else {
      setBettingMode(initialSelectedEvent.market || "parimutuel");
    }
  }, [
    initialView,
    sport,
    initialSelectedEvent,
    setEvent,
    setTimeLeft,
    setBettingMode,
  ]);

  useEffect(() => {
    if (!initialSelectedEvent) {
      return;
    }

    setEvent(initialSelectedEvent);
    setSelectedEventId(initialSelectedEvent.id ?? null);
    setBettingMode(initialSelectedEvent.market || "parimutuel");

    let computedTimeLeft = null;
    if (typeof initialSelectedEvent.endTime === "number") {
      computedTimeLeft = Math.max(initialSelectedEvent.endTime - Date.now(), 0);
    } else if (typeof initialSelectedEvent.timeLeft === "number") {
      computedTimeLeft = Math.max(initialSelectedEvent.timeLeft, 0);
    }
    setTimeLeft(computedTimeLeft);
    setView("currentEvent");
  }, [initialSelectedEvent, setEvent, setTimeLeft, setBettingMode]);

  const pool = usePool(event, event?.market === "parimutuel");
  const myBets = useMyBets(loggedIn, event, sport, dispatch);
  const sideAColor = event?.sideAColor || DEFAULT_SIDE_A_COLOR;
  const sideBColor = event?.sideBColor || DEFAULT_SIDE_B_COLOR;

  const bettingClosed = timeLeft !== null && timeLeft <= 0;
  const eventFinal = event && event.endTime <= Date.now();

  const showMessage = (text, duration = 3000) => {
    setMessage(text);
    if (messageTimeoutRef.current) {
      clearTimeout(messageTimeoutRef.current);
    }
    messageTimeoutRef.current = setTimeout(() => setMessage(null), duration);
  };

  useEffect(() => () => clearTimeout(messageTimeoutRef.current), []);

  useEffect(() => {
    if (["previous", "currentList", "future"].includes(view)) {
      setLastScheduleView(view);
    }
  }, [view]);

  useEffect(() => {
    if (timeLeft === null || timeLeft <= 0) return;
    const interval = setInterval(() => {
      setTimeLeft((prev) => (prev <= 1000 ? 0 : prev - 1000));
    }, 1000);
    return () => clearInterval(interval);
  }, [timeLeft]);

  const handleProfileAction = () => {
    if (view === "profile") {
      setView("currentEvent");
      if (onShowSports) {
        onShowSports();
      }
    } else {
      setView("profile");
      if (onProfileNavigate) {
        onProfileNavigate();
      }
    }
  };

  const handleLogout = async () => {
    try {
      await api.post("/logout");
    } catch (err) {
      console.error(err);
    }

    dispatch({ type: "LOGOUT" });
    setView("currentEvent");
    setSelectedEventId(null);
    setEvent(null);
    setTimeLeft(null);
    setBettingMode(null);
    showMessage("Logged out successfully.");
  };

  const handleBetAmountChange = (e) => {
    const { value } = e.target;

    if (value === "") {
      setBetAmount("");
      return;
    }

    if (/^\d+$/.test(value)) {
      setBetAmount(value);
    } else {
      showMessage("Please enter a valid whole dollar amount");
    }
  };

  const handleBet = async (side) => {
    if (!loggedIn) {
      showMessage("You must log in to place a bet.");
      return;
    }
    const amount = Number(betAmount);
    if (!Number.isInteger(amount) || amount <= 0) {
      showMessage("Please enter a valid whole dollar amount greater than 0");
      return;
    }
    try {
      const eventId = event?.id ?? selectedEventId;
      if (!eventId) {
        showMessage("No event selected for betting");
        return;
      }

      await api.post(`/bet?eventId=${eventId}`, {
        side,
        amount,
      });
      showMessage(`Bet placed on ${side} for $${amount}`);
      const sessionRes = await api.get("/session");
      dispatch({
        type: "UPDATE_BALANCE",
        balance: sessionRes.data.balance,
      });
    } catch (err) {
      console.error(err);
      showMessage(err.response?.data?.error || "Failed to place bet");
    }
  };

  const handleBettingModeSelect = (mode) => {
    setBettingMode(mode);
    if (!bettingMode) {
      setView("currentList");
    } else if (view === "currentEvent") {
      setView(lastScheduleView);
    }
    setEvent(null);
    setSelectedEventId(null);
    setTimeLeft(null);
  };

  return (
    <div className="appShell">
      <div className="appShell__backdrop" aria-hidden="true" />
      <div className="container">
        <header className="appHeader">
          <Logo />
          <div className="appHeader__actions">
            <HeaderAuthButtons
              profileButtonText={view === "profile" ? "← Back" : "Profile"}
              onProfileAction={handleProfileAction}
              onLogout={handleLogout}
            />
          </div>
        </header>

        {sport && (
          <SportCarousel activeSport={sport} activeSportLabel={sportLabel} />
        )}

        {message && <div className="message">{message}</div>}

        <div className="appLayout">
          <aside className="appSidebar">
            <AuthSection sport={sport} />

            {loggedIn && <GetCreditsButton />}

            {view !== "profile" && (
              <div className="viewToggle glassCard">
                <p className="viewToggle__label">Browse the schedule</p>
                <div className="viewToggle__buttons">
                  <button
                    className={`scheduleBtn${
                      view === "previous" ? " scheduleBtn--active" : ""
                    }`}
                    onClick={() => {
                      setSelectedEventId(null);
                      setView("previous");
                      setEvent(null);
                      setTimeLeft(null);
                    }}
                  >
                    Previous Events
                  </button>
                  <button
                    className={`scheduleBtn${
                      view === "currentList" ? " scheduleBtn--active" : ""
                    }`}
                    onClick={() => {
                      setSelectedEventId(null);
                      setView("currentList");
                      setEvent(null);
                      setTimeLeft(null);
                    }}
                  >
                    Active Events
                  </button>
                  <button
                    className={`scheduleBtn${
                      view === "future" ? " scheduleBtn--active" : ""
                    }`}
                    onClick={() => {
                      setSelectedEventId(null);
                      setView("future");
                      setEvent(null);
                      setTimeLeft(null);
                    }}
                  >
                    Upcoming Events
                  </button>
                </div>
              </div>
            )}
          </aside>

          <main className="appMain">
            {view !== "profile" && (
              <section className="modeSelector glassCard">
                <h2 className="modeSelector__title">Choose your Market</h2>
                <div className="modeSelector__buttons">
                  <button
                    type="button"
                    className={`modeSelector__button${
                      isFixedOddsMode ? " modeSelector__button--active" : ""
                    }`}
                    onClick={() => handleBettingModeSelect("fixed")}
                    aria-pressed={isFixedOddsMode}
                  >
                    Fixed-Odds
                  </button>
                  <button
                    type="button"
                    className={`modeSelector__button${
                      isPoolsMode ? " modeSelector__button--active" : ""
                    }`}
                    onClick={() => handleBettingModeSelect("parimutuel")}
                    aria-pressed={isPoolsMode}
                  >
                    Pools
                  </button>
                </div>
              </section>
            )}

            {view === "profile" ? (
              <Profile
                onSelect={(selectedEvent, sportSlug) => {
                  if (onActiveBetSelect && sportSlug) {
                    onActiveBetSelect(sportSlug, selectedEvent);
                  }
                  setEvent(selectedEvent);
                  setSelectedEventId(selectedEvent.id);
                  setTimeLeft(Math.max(selectedEvent.endTime - Date.now(), 0));
                  setView("currentEvent");
                  setBettingMode(selectedEvent.market || "parimutuel");
                }}
              />
            ) : (
              bettingMode && (
                view === "previous" ? (
                  <PreviousEvents
                    sport={sport}
                    market={bettingMode}
                    onSelect={(e) => {
                      setEvent({
                        id: e.id,
                        event: e.event,
                        description: "",
                        endTime: 0,
                        market: e.market || bettingMode,
                        sideA: e.sideA || "",
                        sideB: e.sideB || "",
                        sideAColor: e.sideAColor || DEFAULT_SIDE_A_COLOR,
                        sideBColor: e.sideBColor || DEFAULT_SIDE_B_COLOR,
                        sideAOdds: e.sideAOdds ?? null,
                        sideBOdds: e.sideBOdds ?? null,
                        winner: e.winner || "TBD",
                      });
                      setSelectedEventId(e.id);
                      setTimeLeft(0);
                      setView("currentEvent");
                    }}
                  />
                ) : view === "currentList" ? (
                  <CurrentEvents
                    sport={sport}
                    market={bettingMode}
                    onSelect={(e) => {
                      setEvent({
                        ...e,
                        market: e.market || bettingMode,
                        sideAOdds: e.sideAOdds ?? null,
                        sideBOdds: e.sideBOdds ?? null,
                      });
                      setSelectedEventId(e.id);
                      setTimeLeft(Math.max(e.endTime - Date.now(), 0));
                      setView("currentEvent");
                    }}
                  />
                ) : view === "future" ? (
                  <FutureEvents sport={sport} market={bettingMode} />
                ) : event ? (
                  <section className="eventPanel glassCard">
                    <h2 className="eventTitle">{event.event}</h2>
                    <p className="description">
                      {eventFinal && (!event.winner || event.winner === "TBD")
                        ? "Event in progress, check back soon for results!"
                        : event.description}
                    </p>

                    {timeLeft !== null && (
                      <p className="timer">
                        {timeLeft > 0
                          ? `Betting ends in: ${formatTime(timeLeft)}`
                          : `Winner: ${event?.winner || "TBD"}`}
                      </p>
                    )}

                    {event.market === "parimutuel" ? (
                      <PoolCard pool={pool} final={eventFinal} />
                    ) : (
                      <FixedOddsCard
                        event={event}
                        sideAColor={sideAColor}
                        sideBColor={sideBColor}
                      />
                    )}

                    {!bettingClosed && (
                      <div className="eventPanel__actions">
                        <div className="betInputRow">
                          <label className="betInputLabel" htmlFor="betAmount">
                            Enter your wager
                          </label>
                          <input
                            id="betAmount"
                            type="number"
                            min="1"
                            step="1"
                            value={betAmount}
                            onChange={handleBetAmountChange}
                            placeholder="Whole dollar amount"
                            className="betInput"
                          />
                        </div>

                        <div className="buttonRow">
                          <button
                            className="sideBtn"
                            style={{ backgroundColor: sideAColor }}
                            onClick={() => handleBet(event.sideA)}
                          >
                            Bet on {event.sideA}
                          </button>
                          <button
                            className="sideBtn"
                            style={{ backgroundColor: sideBColor }}
                            onClick={() => handleBet(event.sideB)}
                          >
                            Bet on {event.sideB}
                          </button>
                        </div>
                      </div>
                    )}

                    {loggedIn && (
                      <MyBets
                        bets={myBets}
                        eventFinal={eventFinal}
                        winner={event?.winner}
                      />
                    )}
                  </section>
                ) : (
                  <section className="eventPanel glassCard">
                    <p className="description">
                      {isPoolsMode
                        ? "Select an active event from the schedule."
                        : "Select Pools to view active events in this branch."}
                    </p>
                  </section>
                )
              )
            )}
          </main>

          {view !== "profile" && (
            <aside className="appAside">
              <TopSportEarners sport={sport} />
              <TopSportWins sport={sport} />
            </aside>
          )}
        </div>

        <SupportFooter />
      </div>
    </div>
  );
}

export default App;

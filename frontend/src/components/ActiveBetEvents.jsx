import { useEffect, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";
import { formatTime } from "../utils/time";
import { formatDollars } from "../utils/money";

export default function ActiveBetEvents({ onSelect = () => {} }) {
  const [events, setEvents] = useState([]);
  const [page, setPage] = useState(0);
  const { isAdmin } = useAuthState();

  useEffect(() => {
    const fetchEvents = () => {
      api
        .get("/active-bet-events")
        .then((res) => {
          const evs = res.data.events || [];
          setEvents(
            evs.map((e) => ({
              ...e,
              sport: e.sport,
              timeLeft: Math.max(e.endTime - Date.now(), 0),
            })),
          );
        })
        .catch((err) => console.error(err));
    };
    fetchEvents();
    const interval = setInterval(fetchEvents, 5000);
    return () => clearInterval(interval);
  }, []);

  useEffect(() => {
    const interval = setInterval(() => {
      setEvents((evs) =>
        evs.map((e) => ({
          ...e,
          timeLeft: Math.max(e.endTime - Date.now(), 0),
        })),
      );
    }, 1000);
    return () => clearInterval(interval);
  }, []);

  const start = page * 10;
  const paginated = events.slice(start, start + 10);
  const hasPrev = page > 0;
  const hasNext = start + 10 < events.length;

  return (
    <div className="schedule">
      <h3>Active Bets</h3>
      {events.length === 0 ? (
        <p>No active bets.</p>
      ) : (
        <>
          <ul>
            {paginated.map((e) => {
              const isActive = e.timeLeft > 0;
              const sportSlug = e.sport;
              return (
                <li key={e.id}>
                  <button onClick={() => onSelect(e, sportSlug)}>
                    <div className="scheduleItemHeader">
                      <strong>{e.event}</strong>
                      {isAdmin && <span className="eventIdBadge">ID: {e.id}</span>}
                    </div>
                    {isActive ? (
                      <>
                        <div>{e.description}</div>
                        {e.pools.map((p) => (
                          <div key={p.side}>
                            {p.side}: {formatDollars(p.amount)}
                          </div>
                        ))}
                        <div>Ends In: {formatTime(e.timeLeft)}</div>
                      </>
                    ) : (
                      <>
                        <div>
                          End Date: {new Date(e.endTime).toLocaleString()}
                        </div>
                        {e.pools.map((p) => (
                          <div key={p.side}>
                            {p.side}: {formatDollars(p.amount)}
                          </div>
                        ))}
                        <div>Winner: TBD</div>
                      </>
                    )}
                  </button>
                </li>
              );
            })}
          </ul>
          {(hasPrev || hasNext) && (
            <div className="pagination">
              {hasPrev && (
                <button
                  aria-label="previous page"
                  onClick={() => setPage((p) => Math.max(0, p - 1))}
                >
                  ←
                </button>
              )}
              {hasNext && (
                <button
                  aria-label="next page"
                  onClick={() => setPage((p) => p + 1)}
                >
                  →
                </button>
              )}
            </div>
          )}
        </>
      )}
    </div>
  );
}

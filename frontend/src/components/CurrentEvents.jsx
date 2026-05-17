import { useEffect, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";
import { formatTime } from "../utils/time";
import { formatDollars } from "../utils/money";

const PAGE_SIZE = 10;

const formatAmericanOdds = (odds) => {
  if (odds === null || odds === undefined || Number.isNaN(Number(odds))) {
    return null;
  }
  const numeric = Number(odds);
  if (numeric === 0) return null;
  return numeric > 0 ? `+${numeric}` : `${numeric}`;
};

export default function CurrentEvents({ sport, market, onSelect }) {
  const [events, setEvents] = useState([]);
  const [page, setPage] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const { isAdmin } = useAuthState();

  useEffect(() => {
    setPage(0);
  }, [sport, market]);

  useEffect(() => {
    let ignore = false;
    setIsLoading(true);
    api
      .get(
        `/active-events?sport=${sport}&market=${market}&page=${page}&limit=${PAGE_SIZE}`,
      )
      .then((res) => {
        if (ignore) return;
        const evs = res.data.events || [];
        setHasMore(Boolean(res.data.hasMore));
        setEvents(
          evs.map((e) => ({
            ...e,
            timeLeft: Math.max(e.endTime - Date.now(), 0),
          })),
        );
        setIsLoading(false);
      })
      .catch((err) => {
        if (!ignore) console.error(err);
        if (!ignore) setIsLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [sport, market, page]);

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

  const hasPrev = page > 0;
  const renderMarketDetails = (event) => {
    if (market === "fixed") {
      const formattedSideA = formatAmericanOdds(event.sideAOdds);
      const formattedSideB = formatAmericanOdds(event.sideBOdds);

      if (!formattedSideA || !formattedSideB) {
        return <div>Odds Unavailable</div>;
      }

      return (
        <>
          <div>{event.sideA ?? "Side A"}: {formattedSideA}</div>
          <div>{event.sideB ?? "Side B"}: {formattedSideB}</div>
        </>
      );
    }

    return (event.pools ?? []).map((p) => (
      <div key={p.side}>
        {p.side}: {formatDollars(p.amount)}
      </div>
    ));
  };

  return (
    <div className="schedule">
      <h3>Active Events</h3>
      {isLoading ? (
        <p>Loading events...</p>
      ) : events.length === 0 ? (
        <p>No active events.</p>
      ) : (
        <>
          <ul>
            {events.map((e) => (
              <li key={e.id}>
                <button onClick={() => onSelect(e)}>
                  <div className="scheduleItemHeader">
                    <strong>{e.event}</strong>
                    {isAdmin && (
                      <span className="eventIdBadge">ID: {e.id}</span>
                    )}
                  </div>
                  <div>{e.description}</div>
                  {renderMarketDetails(e)}
                  <div>Ends In: {formatTime(e.timeLeft)}</div>
                </button>
              </li>
            ))}
          </ul>
          {(hasPrev || hasMore) && (
            <div className="pagination">
              {hasPrev && (
                <button
                  aria-label="previous page"
                  onClick={() => setPage((p) => Math.max(0, p - 1))}
                >
                  ←
                </button>
              )}
              {hasMore && (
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

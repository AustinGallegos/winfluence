import { useEffect, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";

const PAGE_SIZE = 10;

export default function FutureEvents({ sport, market }) {
  const [events, setEvents] = useState([]);
  const [page, setPage] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const { isAdmin } = useAuthState();

  useEffect(() => {
    setPage(0);
  }, [sport, market]);

  useEffect(() => {
    let ignore = false;
    api
      .get(
        `/upcoming-events?sport=${sport}&market=${market}&page=${page}&limit=${PAGE_SIZE}`,
      )
      .then((res) => {
        if (ignore) return;
        setHasMore(Boolean(res.data.hasMore));
        setEvents(res.data.events || []);
      })
      .catch((err) => {
        if (!ignore) console.error(err);
      });
    return () => {
      ignore = true;
    };
  }, [sport, market, page]);

  const hasPrev = page > 0;

  return (
    <div className="schedule">
      <h3>Upcoming Events</h3>
      {events.length === 0 ? (
        <p>No upcoming events.</p>
      ) : (
        <>
          <ul>
            {events.map((e) => (
              <li key={e.id}>
                <div className="scheduleItemHeader">
                  <strong>{e.event}</strong>
                  {isAdmin && <span className="eventIdBadge">ID: {e.id}</span>}
                </div>
                <div>{new Date(e.startTime).toLocaleString()}</div>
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

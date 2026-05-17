import { useEffect, useState } from 'react';
import api from '../api';
import { useAuthState } from '../context/AuthContext';
import { formatDollars } from '../utils/money';

export default function PreviousBetEvents({ onSelect = () => {} }) {
  const [events, setEvents] = useState([]);
  const [page, setPage] = useState(0);
  const { isAdmin } = useAuthState();

  useEffect(() => {
    let cancelled = false;

    api
      .get('/previous-bet-events')
      .then((res) => {
        if (!cancelled) {
          setEvents(res?.data?.events || []);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          console.error(err);
          setEvents([]);
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  const start = page * 10;
  const paginated = events.slice(start, start + 10);
  const hasPrev = page > 0;
  const hasNext = start + 10 < events.length;

  return (
    <div className="schedule">
      <h3>Previous Bets</h3>
      {events.length === 0 ? (
        <p>No previous bets.</p>
      ) : (
        <>
          <ul>
            {paginated.map((event) => {
              const endDate = new Date(event.endTime);
              return (
                <li key={event.id}>
                  <button onClick={() => onSelect(event, event.sport)}>
                    <div className="scheduleItemHeader">
                      <strong>{event.event}</strong>
                      {isAdmin && <span className="eventIdBadge">ID: {event.id}</span>}
                    </div>
                    {event.description && <div>{event.description}</div>}
                    <div>Winner: {event.winner || 'TBD'}</div>
                    <div>Ended: {endDate.toLocaleString()}</div>
                    {event.pools?.map((pool) => (
                      <div key={pool.side}>
                        {pool.side}: {formatDollars(pool.amount)}
                      </div>
                    ))}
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
                <button aria-label="next page" onClick={() => setPage((p) => p + 1)}>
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

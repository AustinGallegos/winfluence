import { useEffect, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";

export default function Schedule({ sport }) {
  const [events, setEvents] = useState([]);
  const { isAdmin } = useAuthState();

  useEffect(() => {
    api
      .get(`/upcoming-events?sport=${sport}`)
      .then((res) => setEvents(res.data.events || []))
      .catch((err) => console.error(err));
  }, [sport]);

  return (
    <div className="schedule">
      <h3>Upcoming Events</h3>
      {events.length === 0 ? (
        <p>No upcoming events.</p>
      ) : (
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
      )}
    </div>
  );
}

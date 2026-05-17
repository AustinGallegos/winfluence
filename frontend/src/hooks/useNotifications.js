import { useEffect, useState } from "react";
import { API_BASE_URL } from "../config";

export default function useNotifications(loggedIn) {
  const [items, setItems] = useState([]);
  const [hasUnread, setHasUnread] = useState(false);
  const [error, setError] = useState(null);

  useEffect(() => {
    if (!loggedIn) {
      setItems([]);
      setHasUnread(false);
      setError(null);
      return;
    }

    const source = new EventSource(`${API_BASE_URL}/notifications`, {
      withCredentials: true,
    });

    source.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        const notifications = Array.isArray(data.notifications)
          ? data.notifications
          : [];
        setItems(notifications);
        setHasUnread(notifications.some((notification) => notification && !notification.seen));
        setError(null);
      } catch (err) {
        console.error(err);
        setError(err);
      }
    };

    source.onerror = (err) => {
      console.error(err);
      setError(err instanceof Error ? err : new Error("EventSource failed"));
      source.close();
    };

    return () => {
      source.close();
    };
  }, [loggedIn]);

  useEffect(() => {
    if (!loggedIn) {
      setItems([]);
      setHasUnread(false);
      setError(null);
    }
  }, [loggedIn]);

  return { items, hasUnread, error };
}

import { useEffect, useState } from "react";
import api from "../api";
import { API_BASE_URL } from "../config";

export default function useMyBets(loggedIn, event, sport, dispatch) {
  const [bets, setBets] = useState([]);

  useEffect(() => {
    if (!loggedIn || !event?.id) return;

    setBets([]);

    const params = new URLSearchParams();
    params.set("eventID", String(event.id));
    if (sport) params.set("sport", sport);

    const source = new EventSource(
      `${API_BASE_URL}/mybets?${params.toString()}`,
      { withCredentials: true }
    );

    source.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        setBets(data.bets ?? []);
      } catch (err) {
        console.error(err);
        return;
      }

      api
        .get("/session")
        .then((sessionRes) => {
          dispatch({
            type: "UPDATE_BALANCE",
            balance: sessionRes.data.balance,
          });
        })
        .catch((err) => console.error(err));
    };

    source.onerror = (err) => {
      console.error(err);
      source.close();
    };

    return () => {
      source.close();
    };
  }, [loggedIn, event?.id, sport, dispatch]);

  useEffect(() => {
    if (!loggedIn) setBets([]);
  }, [loggedIn]);

  return bets;
}

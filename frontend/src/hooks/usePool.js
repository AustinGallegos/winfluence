import { useEffect, useState } from "react";
import { API_BASE_URL } from "../config";
import {
  DEFAULT_SIDE_A_COLOR,
  DEFAULT_SIDE_B_COLOR,
} from "../constants/colors";

const initialPool = {
  sideA: "",
  sideB: "",
  sideAColor: DEFAULT_SIDE_A_COLOR,
  sideBColor: DEFAULT_SIDE_B_COLOR,
  totalA: 0,
  totalB: 0,
  totalPool: 0,
  payoutA: 1,
  payoutB: 1,
};

export default function usePool(event, enabled = true) {
  const [pool, setPool] = useState(() => ({ ...initialPool }));

  useEffect(() => {
    if (!enabled || event?.market !== "parimutuel" || !event?.id) {
      setPool({ ...initialPool });
      return;
    }

    // reset pool when switching events
    setPool({ ...initialPool });

    const source = new EventSource(
      `${API_BASE_URL}/pool?eventID=${event.id}`,
      { withCredentials: true }
    );

    source.onmessage = (e) => {
      try {
        const data = JSON.parse(e.data);
        setPool({
          sideA: data.sideA,
          sideB: data.sideB,
          sideAColor: data.sideAColor || DEFAULT_SIDE_A_COLOR,
          sideBColor: data.sideBColor || DEFAULT_SIDE_B_COLOR,
          totalA: data.totalA ?? 0,
          totalB: data.totalB ?? 0,
          totalPool: data.totalPool ?? 0,
          payoutA: data.payoutA ?? 1,
          payoutB: data.payoutB ?? 1,
        });
      } catch (err) {
        console.error(err);
      }
    };

    source.onerror = (err) => {
      console.error(err);
      source.close();
    };

    return () => {
      source.close();
    };
  }, [event?.id, event?.market, enabled]);

  return pool;
}

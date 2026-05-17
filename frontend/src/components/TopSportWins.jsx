import { useEffect, useState } from "react";
import api from "../api";
import { useAuthState } from "../context/AuthContext";

const PAGE_SIZE = 10;

const formatWins = (wins) => {
  const value = wins.toLocaleString("en-US");
  return `${value} ${wins === 1 ? "Win" : "Wins"}`;
};

export default function TopSportWins({ sport }) {
  const { loggedIn } = useAuthState();
  const [leaders, setLeaders] = useState([]);
  const [yourRank, setYourRank] = useState(null);
  const [yourWins, setYourWins] = useState(null);
  const [error, setError] = useState(null);
  const [page, setPage] = useState(0);
  const [requestedPage, setRequestedPage] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const sportLabel = sport.toUpperCase();

  useEffect(() => {
    setPage(0);
    setRequestedPage(0);
  }, [sport]);

  useEffect(() => {
    if (!sport) return;
    setError(null);
    setIsLoading(true);
    let isCurrent = true;
    api
      .get("/top-sport-wins", {
        params: { sport, page: requestedPage, limit: PAGE_SIZE },
      })
      .then((res) => {
        if (!isCurrent) return;
        const leadersData = res.data.leaders ?? [];
        setLeaders(leadersData);
        setHasMore(Boolean(res.data.hasMore));
        setPage(requestedPage);
        if (
          typeof res.data.yourRank === "number" &&
          typeof res.data.yourWins === "number"
        ) {
          setYourRank(res.data.yourRank);
          setYourWins(res.data.yourWins);
        }
        setIsLoading(false);
      })
      .catch((err) => {
        if (!isCurrent) return;
        console.error(err);
        setError("Unable to load top wins.");
        setHasMore(false);
        setIsLoading(false);
        setRequestedPage(page);
      });

    return () => {
      isCurrent = false;
    };
  }, [sport, requestedPage]);

  useEffect(() => {
    if (!loggedIn) {
      setYourRank(null);
      setYourWins(null);
    }
  }, [loggedIn]);

  if (error)
    return (
      <section className="leaderboardCard topSportWinsLeaderboard glassCard">
        <div className="leaderboardCard__header">
          <h2>Top {sportLabel} Wins</h2>
          <p className="leaderboardCard__subtitle">Among All Users</p>
        </div>
        <p className="leaderboardCard__error">{error}</p>
      </section>
    );

  if (leaders.length === 0) return null;

  const hasPrev = page > 0;
  const offsetRank = page * PAGE_SIZE;

  const goToPage = (nextPage) => {
    if (isLoading || nextPage === requestedPage) return;
    setRequestedPage(nextPage);
  };

  return (
    <section className="leaderboardCard topSportWinsLeaderboard glassCard">
      <div className="leaderboardCard__header">
        <h2>Top {sportLabel} Wins</h2>
        <p className="leaderboardCard__subtitle">Among All Users</p>
      </div>
      <ol className="leaderboardCard__list">
        {leaders.map((l, idx) => (
          <li key={`${l.username}-${idx}`} className="leaderboardCard__item">
            <span className="leaderboardCard__rank">
              #{(offsetRank + idx + 1).toLocaleString("en-US")}
            </span>
            <span className="leaderboardCard__name">{l.username}</span>
            <span className="leaderboardCard__value">{formatWins(l.wins)}</span>
          </li>
        ))}
      </ol>
      {(hasPrev || hasMore) && (
        <div className="pagination">
          {hasPrev && (
            <button
              aria-label="previous page"
              disabled={isLoading}
              onClick={() => goToPage(Math.max(0, page - 1))}
            >
              ←
            </button>
          )}
          {hasMore && (
            <button
              aria-label="next page"
              disabled={isLoading}
              onClick={() => goToPage(page + 1)}
            >
              →
            </button>
          )}
        </div>
      )}
      {loggedIn && yourRank !== null && yourWins !== null && (
        <div className="leaderboardCard__meta">
          <span>Your Rank</span>
          <span>
            #{yourRank.toLocaleString("en-US")} · {formatWins(yourWins)}
          </span>
        </div>
      )}
    </section>
  );
}

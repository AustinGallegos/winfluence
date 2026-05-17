import { formatDollars } from "../utils/money";

export default function MyBets({ bets, eventFinal = false, winner }) {
  const hasWinner = winner && winner !== "TBD";
  const isDraw = hasWinner && winner === "Draw";
  const formatOdds = (odds) => (odds > 0 ? `+${odds}` : `${odds}`);

  const betTotals = Object.values(
    (bets || []).reduce((acc, bet) => {
      const oddsKey = bet.odds ?? null;
      const key = `${bet.side}-${oddsKey ?? "no-odds"}`;
      if (!acc[key]) {
        acc[key] = { side: bet.side, odds: oddsKey, amount: 0, payout: 0 };
      }
      acc[key].amount += bet.amount;
      acc[key].payout += bet.payout;
      return acc;
    }, {}),
  );

  return (
    <div className="myBetsCard">
      <h3>My Position</h3>
      {!bets || bets.length === 0 ? (
        <p>No bets placed.</p>
      ) : (
        <ul>
          {eventFinal && (
            hasWinner ? (
              (() => {
                const total = bets.reduce((sum, b) => {
                  if (isDraw) {
                    return sum;
                  }
                  return sum + (b.side === winner ? b.payout - b.amount : -b.amount);
                }, 0);
                const sign = total > 0 ? "+" : total < 0 ? "-" : "";
                return (
                  <li key="total">
                    Net Return: {sign}
                    {formatDollars(Math.abs(total))}
                  </li>
                );
              })()
            ) : (
              <li key="total">Net Return: TBD</li>
            )
          )}
          {betTotals.map((b) => {
            const sideLabel =
              b.odds != null ? `${b.side} (${formatOdds(b.odds)})` : b.side;
            const rowKey = `${b.side}-${b.odds ?? "no-odds"}`;
            if (eventFinal && hasWinner) {
              if (isDraw) {
                return (
                  <li key={rowKey}>
                    {sideLabel} - {formatDollars(b.amount)} → Refunded
                  </li>
                );
              }
              if (b.side === winner) {
                return (
                  <li key={rowKey}>
                    {sideLabel} - {formatDollars(b.amount)} → Payout: {formatDollars(b.payout)}
                  </li>
                );
              }
              return (
                <li key={rowKey}>
                  {sideLabel} - {formatDollars(b.amount)} → Loss
                </li>
              );
            }
            return (
              <li key={rowKey}>
                {sideLabel} - {formatDollars(b.amount)} → To Win: {formatDollars(
                  b.payout - b.amount,
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}

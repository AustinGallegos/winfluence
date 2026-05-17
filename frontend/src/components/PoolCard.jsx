import { formatDollars } from "../utils/money";
import {
  DEFAULT_SIDE_A_COLOR,
  DEFAULT_SIDE_B_COLOR,
} from "../constants/colors";

export default function PoolCard({ pool, final = false }) {
  const label = final ? "Final Pool" : "Current Pool";
  const shareA = pool.totalPool ? (pool.totalA / pool.totalPool) * 100 : 0;
  const shareB = pool.totalPool ? (pool.totalB / pool.totalPool) * 100 : 0;
  const sideAColor = pool.sideAColor || DEFAULT_SIDE_A_COLOR;
  const sideBColor = pool.sideBColor || DEFAULT_SIDE_B_COLOR;
  return (
    <div className="poolCard">
      <h3>{label}: {formatDollars(pool.totalPool)}</h3>
      <div className="poolRow">
        <div
          className="poolSide"
          style={{ backgroundColor: sideAColor }}
        >
          <strong>{pool.sideA}:</strong> {formatDollars(pool.totalA)}
          <br />
          <span>Payout: x{pool.payoutA.toFixed(2)}</span>
          <br />
          <span>Share: {shareA.toFixed(2)}%</span>
        </div>
        <div
          className="poolSide"
          style={{ backgroundColor: sideBColor }}
        >
          <strong>{pool.sideB}:</strong> {formatDollars(pool.totalB)}
          <br />
          <span>Payout: x{pool.payoutB.toFixed(2)}</span>
          <br />
          <span>Share: {shareB.toFixed(2)}%</span>
        </div>
      </div>
    </div>
  );
}

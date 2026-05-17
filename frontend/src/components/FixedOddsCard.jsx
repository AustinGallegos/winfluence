const formatAmericanOdds = (odds) => {
  if (odds === null || odds === undefined || Number.isNaN(Number(odds))) {
    return null;
  }
  const numeric = Number(odds);
  if (numeric === 0) return null;
  return numeric > 0 ? `+${numeric}` : `${numeric}`;
};

export default function FixedOddsCard({
  event,
  sideAColor,
  sideBColor,
}) {
  const sideAOdds = event?.sideAOdds;
  const sideBOdds = event?.sideBOdds;
  const formattedSideA = formatAmericanOdds(sideAOdds);
  const formattedSideB = formatAmericanOdds(sideBOdds);

  return (
    <div className="poolCard">
      <h3>American Lines</h3>
      <div className="poolRow">
        <div className="poolSide" style={{ backgroundColor: sideAColor }}>
          <strong>{event?.sideA}:</strong>{" "}
          {formattedSideA ?? "Odds Unavailable"}
        </div>
        <div className="poolSide" style={{ backgroundColor: sideBColor }}>
          <strong>{event?.sideB}:</strong>{" "}
          {formattedSideB ?? "Odds Unavailable"}
        </div>
      </div>
    </div>
  );
}

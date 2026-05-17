-- name: CreateEventOddsSnapshot :one
INSERT INTO event_odds_snapshots (event_id, side_a_odds, side_b_odds)
VALUES ($1, $2, $3)
RETURNING id, event_id, side_a_odds, side_b_odds, created_at;

-- name: GetLatestEventOddsSnapshot :one
SELECT id, event_id, side_a_odds, side_b_odds, created_at
FROM event_odds_snapshots
WHERE event_id = $1
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: GetEventOddsSnapshot :one
SELECT id, event_id, side_a_odds, side_b_odds, created_at
FROM event_odds_snapshots
WHERE id = $1;

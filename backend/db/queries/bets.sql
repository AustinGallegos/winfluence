-- name: CreateBet :one
INSERT INTO bets (user_id, event_id, side, amount, odds_snapshot_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetBetsByUserEvent :many
SELECT * FROM bets
WHERE user_id = $1 AND event_id = $2;

-- name: ListBetsByEventSide :many
SELECT id, user_id, event_id, side, amount, odds_snapshot_id, created_at
FROM bets
WHERE event_id = $1 AND side = $2;

-- name: ListBetsByEvent :many
SELECT id, user_id, event_id, side, amount, odds_snapshot_id, created_at
FROM bets
WHERE event_id = $1;

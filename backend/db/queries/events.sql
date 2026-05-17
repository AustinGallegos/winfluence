-- name: CreateEvent :one
INSERT INTO events (name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds;

-- name: ListActiveEvents :many
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE end_time > now() AND start_time <= now() AND sport = $1 AND market = $2
ORDER BY end_time ASC, id ASC
LIMIT $3 OFFSET $4;

-- name: GetEvent :one
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE id = $1;

-- name: GetMostRecentEvent :one
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE end_time <= now() AND sport = $1
ORDER BY end_time DESC
LIMIT 1;

-- name: SetEventWinner :exec
UPDATE events SET winner = $2 WHERE id = $1;

-- name: UpdateEventOdds :one
UPDATE events
SET side_a_odds = $2,
    side_b_odds = $3
WHERE id = $1
RETURNING id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds;

-- name: ListUpcomingEvents :many
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE start_time > now() AND sport = $1 AND market = $2
ORDER BY start_time ASC, id ASC
LIMIT $3 OFFSET $4;

-- name: GetNextEvent :one
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE start_time > now() AND sport = $1
ORDER BY start_time ASC
LIMIT 1;

-- name: ListPreviousEvents :many
SELECT id, name, description, start_time, end_time, winner, sport, side_a, side_b, side_a_color, side_b_color, market, side_a_odds, side_b_odds FROM events
WHERE end_time <= now() AND sport = $1 AND market = $2
ORDER BY end_time DESC, id DESC
LIMIT $3 OFFSET $4;

-- name: ListEventsWithUserActiveBets :many
SELECT DISTINCT e.id, e.name, e.description, e.start_time, e.end_time, e.winner, e.sport, e.side_a, e.side_b, e.side_a_color, e.side_b_color, e.market, e.side_a_odds, e.side_b_odds
        FROM events e
JOIN bets b ON b.event_id = e.id
WHERE b.user_id = $1 AND e.winner IS NULL
ORDER BY e.end_time ASC, e.id ASC;

-- name: ListEventsWithUserSettledBets :many
SELECT DISTINCT e.id, e.name, e.description, e.start_time, e.end_time, e.winner, e.sport, e.side_a, e.side_b, e.side_a_color, e.side_b_color, e.market, e.side_a_odds, e.side_b_odds
        FROM events e
JOIN bets b ON b.event_id = e.id
WHERE b.user_id = $1 AND e.winner IS NOT NULL
ORDER BY e.end_time DESC, e.id DESC;

-- name: ListFinishedEventsNoWinner :many
SELECT id, name FROM events
WHERE end_time <= now() AND sport = $1 AND winner is NULL AND market = $2
ORDER BY end_time DESC, id DESC;

-- name: GetEventBySportAndEndTime :one
SELECT name, end_time FROM events
WHERE name = $1 AND end_time = $2 AND sport = $3 AND market = $4
LIMIT 1;

-- name: GetPreviousAndActiveEvent :one
SELECT name, end_time FROM events
WHERE start_time < now() AND sport = $1
ORDER BY end_time DESC
LIMIT 1;

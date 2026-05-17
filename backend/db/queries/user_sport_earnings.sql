-- name: AddUserSportEarnings :one
INSERT INTO user_sport_earnings (user_id, sport, earnings)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, sport)
DO UPDATE SET earnings = user_sport_earnings.earnings + EXCLUDED.earnings
RETURNING user_id, sport, earnings;

-- name: ListTopSportEarners :many
SELECT u.username, ue.earnings
FROM user_sport_earnings ue
JOIN users u ON u.id = ue.user_id
WHERE ue.sport = $1
ORDER BY ue.earnings DESC
LIMIT $2 OFFSET $3;

-- name: GetUserSportEarningsRank :one
SELECT rank FROM (
    SELECT user_id, RANK() OVER (ORDER BY earnings DESC) AS rank
    FROM user_sport_earnings
    WHERE sport = $2
) AS ranked
WHERE user_id = $1;

-- name: GetUserSportEarnings :one
SELECT user_id, sport, earnings
FROM user_sport_earnings
WHERE user_id = $1 AND sport = $2;

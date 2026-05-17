-- name: CreateUser :one
INSERT INTO users (username, email, password, is_admin, is_verified)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, username, email, password, is_admin, is_verified, balance;

-- name: GetUserByUsername :one
SELECT id, username, email, password, is_admin, is_verified, balance FROM users
WHERE username = $1;

-- name: GetUserByEmail :one
SELECT id, username, email, password, is_admin, is_verified, balance FROM users
WHERE email = $1;

-- name: GetUser :one
SELECT id, username, email, password, is_admin, is_verified, balance FROM users
WHERE id = $1;

-- name: CreditUserBalance :one
UPDATE users
SET balance = balance + $2
WHERE id = $1
RETURNING id, username, email, password, is_admin, is_verified, balance;

-- name: DebitUserBalanceIfSufficient :one
UPDATE users
SET balance = balance - $2
WHERE id = $1
  AND balance >= $2
RETURNING id, username, email, password, is_admin, is_verified, balance;

-- name: MarkUserVerified :exec
UPDATE users SET is_verified = TRUE WHERE id = $1;

-- name: ListTopBalances :many
SELECT username, balance FROM users
ORDER BY balance DESC
LIMIT $1 OFFSET $2;

-- name: GetUserRank :one
SELECT rank FROM (
    SELECT id, RANK() OVER (ORDER BY balance DESC) AS rank
    FROM users
) AS ranked_users
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users SET password = $2 WHERE id = $1;

-- name: UpdateUsername :exec
UPDATE users SET username = $2 WHERE id = $1;

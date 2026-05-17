-- name: CreatePasswordResetToken :one
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, created_at, expires_at, used;

-- name: GetPasswordResetToken :one
SELECT id, user_id, token_hash, created_at, expires_at, used
FROM password_reset_tokens
WHERE token_hash = $1;

-- name: MarkPasswordResetTokenUsed :exec
UPDATE password_reset_tokens
SET used = TRUE
WHERE id = $1;

-- name: InvalidatePasswordResetTokensForUser :exec
UPDATE password_reset_tokens
SET used = TRUE
WHERE user_id = $1 AND used = FALSE;

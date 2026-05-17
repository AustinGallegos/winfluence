-- name: CreateVerificationToken :exec
INSERT INTO verification_tokens (token, user_id, expires_at)
VALUES ($1, $2, now() + interval '15 minutes');

-- name: GetVerificationToken :one
SELECT token, user_id, expires_at FROM verification_tokens
WHERE token = $1 AND expires_at > now();

-- name: DeleteVerificationToken :exec
DELETE FROM verification_tokens WHERE token = $1;

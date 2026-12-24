-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: LockSetup :exec
SELECT pg_advisory_xact_lock(724001);

-- name: CreateUser :one
INSERT INTO users (username, name, password_hash) VALUES ($1, $2, $3) RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1 AND disabled_at IS NULL;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: ListUsers :many
SELECT id, username, name, created_at, disabled_at FROM users ORDER BY name;

-- name: SetUserPassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: SetUserDisabled :exec
UPDATE users SET disabled_at = CASE WHEN sqlc.arg(disabled)::boolean THEN now() END WHERE id = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at) VALUES ($1, $2, $3, $4);

-- name: GetSession :one
SELECT s.csrf_token, s.expires_at, u.id AS user_id, u.username, u.name
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND u.disabled_at IS NULL;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- name: CreateMCPToken :one
INSERT INTO mcp_tokens (name, token_hash, scope, created_by) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListMCPTokens :many
SELECT t.id, t.name, t.scope, t.created_at, t.last_used_at, t.revoked_at, u.name AS created_by_name
FROM mcp_tokens t JOIN users u ON u.id = t.created_by
ORDER BY t.revoked_at IS NOT NULL, t.created_at DESC;

-- name: RevokeMCPToken :execrows
UPDATE mcp_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL;

-- name: UseMCPToken :one
UPDATE mcp_tokens SET last_used_at = now() WHERE token_hash = $1 AND revoked_at IS NULL
RETURNING id, name, scope;

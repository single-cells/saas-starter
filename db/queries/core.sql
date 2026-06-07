-- name: GetSystemSetting :one
SELECT value FROM system_settings WHERE key = $1;

-- name: UpsertSystemSetting :exec
INSERT INTO system_settings(key, value) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = now();

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = lower($1);

-- name: ListUserWorkspaces :many
SELECT w.id, w.type, w.name, w.slug, m.role
FROM workspaces w
JOIN memberships m ON m.workspace_id = w.id
WHERE m.user_id = $1 AND m.active
ORDER BY w.created_at;


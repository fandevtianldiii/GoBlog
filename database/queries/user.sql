
-- name: GetUsers :many
SELECT id, username, full_name, created_at
FROM users ORDER BY created_at DESC;

-- name: GetUserByUsername :one
SELECT id, username, full_name, created_at
FROM users WHERE username = $1 LIMIT 1;

-- name: CreateUser :exec
INSERT INTO users (
    username,
    email,
    password_hash,
    full_name
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: UpdateUser :exec
UPDATE users
SET 
    email = COALESCE(sqlc.narg(email), email),
    full_name = COALESCE(sqlc.narg(full_name), full_name),
    profile_pic_url = COALESCE(sqlc.narg(profile_pic_url), profile_pic_url)
WHERE
    username = sqlc.arg(username)
RETURNING *;

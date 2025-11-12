-- name: CreateUser :one
INSERT INTO users(username, email)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByApiKey :one
SELECT * FROM users
WHERE api_key = $1;
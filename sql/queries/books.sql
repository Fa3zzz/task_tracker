-- name: InsertBook :one
INSERT INTO books (title, author, pages, completed, percentage_completed, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetBooksByUserID :many
SELECT * FROM books
WHERE user_id = $1;

-- name: UpdateBookCompletion :one
UPDATE books
SET completed = $2, percentage_completed = $3
WHERE user_id = $1 AND id = $4
RETURNING *;

-- name: GetBookByID :one
SELECT * FROM books
WHERE id = $1 AND user_id = $2;
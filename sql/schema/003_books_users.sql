-- +goose Up
ALTER TABLE books
ADD COLUMN user_id INT NOT NULL REFERENCES users(id);

-- +goose Down
ALTER TABLE books
DROP COLUMN user_id;
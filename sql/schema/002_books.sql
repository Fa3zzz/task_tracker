-- +goose Up
CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT NOT NULL, 
    pages INT NOT NULL,
    completed INT NOT NULL DEFAULT 0, 
    percentage_completed FLOAT NOT NULL DEFAULT 0.0
);

-- +goose Down
DROP TABLE books;
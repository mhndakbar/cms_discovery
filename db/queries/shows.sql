-- name: CreateShow :one
INSERT INTO shows (type, title, description)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetShowByID :one
SELECT * FROM shows WHERE id = $1;

-- name: ListShows :many
SELECT * FROM shows;
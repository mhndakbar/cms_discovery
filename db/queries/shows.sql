-- name: CreateShow :one
INSERT INTO shows (type, title, description, category_id, language, duration, publish_date, media_url, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateShow :one
UPDATE shows
SET type = $2, title = $3, description = $4, category_id = $5, language = $6, duration = $7, publish_date = $8, media_url = $9, source = $10
WHERE id = $1
RETURNING *;

-- name: GetShowByID :one
SELECT * FROM shows WHERE id = $1;

-- name: ListShows :many
SELECT * FROM shows
ORDER BY created_at DESC
LIMIT $1
OFFSET $2;

-- name: ListShowsByCategoryID :many
SELECT * FROM shows
WHERE category_id = $1
ORDER BY created_at DESC
LIMIT $2
OFFSET $3;

-- name: DeleteShow :exec
DELETE FROM shows WHERE id = $1;
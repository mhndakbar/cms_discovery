-- name: CreateEpisode :one
INSERT INTO episodes (show_id, category_id, title, description, language, duration, publish_date, media_url, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetEpisodeByID :one
SELECT * FROM episodes WHERE id = $1;

-- name: ListEpisodes :many
SELECT * FROM episodes;
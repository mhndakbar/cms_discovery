-- name: CreateShow :one
INSERT INTO shows (type, title, description, category, language, duration, publish_date, media_url, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateShow :one
UPDATE shows
SET type = $2, title = $3, description = $4, category = $5, language = $6, duration = $7, publish_date = $8, media_url = $9, source = $10
WHERE id = $1
RETURNING *;

-- name: GetShowByID :one
SELECT * FROM shows WHERE id = $1;

-- name: ListShows :many
SELECT * FROM shows
ORDER BY created_at DESC
limit $1
offset $2;

-- name: SearchWithFilters :many
SELECT
  id, type, title, description, category, language, duration, publish_date, media_url, source, created_at, updated_at
FROM shows
WHERE (sqlc.narg(type)::text     IS NULL OR type::text      = sqlc.narg(type)::text)
  AND (sqlc.narg(category)::text IS NULL OR category        = sqlc.narg(category)::text)
  AND (sqlc.narg(keyword)::text  IS NULL OR (title ILIKE '%' || sqlc.narg(keyword)::text || '%'
                                          OR  description ILIKE '%' || sqlc.narg(keyword)::text || '%'))
  AND (sqlc.narg(language)::text IS NULL OR language        = sqlc.narg(language)::text)
ORDER BY created_at DESC
LIMIT  sqlc.arg(lim)
OFFSET sqlc.arg(off);

-- name: DeleteShow :exec
DELETE FROM shows WHERE id = $1;
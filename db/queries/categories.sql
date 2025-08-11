-- name: CreateCategory :one
INSERT INTO categories (name)
VALUES ($1)
RETURNING *;

-- name: UpdateCategory :one
UPDATE categories
SET name = $2
WHERE id = $1
RETURNING *;

-- name: GetCategoryByID :one
SELECT * FROM categories WHERE id = $1;

-- name: ListCategories :many
SELECT * FROM categories
ORDER BY created_at DESC
LIMIT $1
OFFSET $2;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = $1;
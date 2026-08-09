-- name: CreateMenuItem :one
INSERT INTO menu_items (id, name, description, price, image)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetMenuItemByID :one
SELECT id, name, description, price, image, created_at, updated_at
FROM menu_items
WHERE id = $1;

-- name: ListMenuItems :many
SELECT id, name, description, price, image, created_at, updated_at
FROM menu_items
ORDER BY name ASC
LIMIT $1 OFFSET $2;

-- name: UpdateMenuItem :one
UPDATE menu_items
SET 
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    price = COALESCE(sqlc.narg('price'), price),
    image = COALESCE(sqlc.narg('image'), image),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteMenuItem :exec
DELETE FROM menu_items
WHERE id = $1;
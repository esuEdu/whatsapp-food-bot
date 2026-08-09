-- name: CreateCustomer :one
INSERT INTO customers (id, name, address, phone)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCustomerByPhone :one
SELECT id, name, address, phone, created_at, updated_at
FROM customers
WHERE phone = $1;

-- name: GetCustomerByID :one
SELECT id, name, address, phone, created_at, updated_at
FROM customers
WHERE id = $1;

-- name: ListCustomers :many
SELECT id, name, address, phone, created_at, updated_at
FROM customers
ORDER BY name ASC
LIMIT $1 OFFSET $2;

-- name: UpdateCustomer :one
UPDATE customers
SET 
    name = COALESCE(sqlc.narg('name'), name),
    address = COALESCE(sqlc.narg('address'), address),
    phone = COALESCE(sqlc.narg('phone'), phone),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteCustomer :exec
DELETE FROM customers
WHERE id = $1;
-- Insert parent order
-- name: CreateOrder :one
INSERT INTO orders (id, customer_id, status)
VALUES ($1, $2, $3)
RETURNING *;

-- Bulk insert order items
-- name: CreateOrderItems :copyfrom
INSERT INTO order_items (id, order_id, menu_item_id, quantity, unit_price)
VALUES ($1, $2, $3, $4, $5);

-- List orders with pagination
-- name: ListOrders :many
SELECT id, customer_id, status, created_at, updated_at
FROM orders
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- Fetch order with items
-- name: GetOrderWithItems :many
SELECT
    o.id AS order_id,
    o.customer_id,
    o.status,
    i.id AS item_id,
    i.menu_item_id,
    i.quantity,
    i.unit_price
FROM orders o
INNER JOIN order_items i ON o.id = i.order_id
WHERE o.id = $1;

-- Update order status
-- name: UpdateOrderStatus :one
UPDATE orders
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

CREATE TYPE order_status AS ENUM (
    'pending',
    'confirmed',
    'preparing',
    'ready',
    'delivered',
    'cancelled'
);

ALTER TABLE orders
    ADD COLUMN status order_status NOT NULL DEFAULT 'pending';

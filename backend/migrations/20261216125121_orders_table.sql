-- +goose Up
CREATE TYPE order_status AS ENUM (
    'pending',
    'paid',
    'cancelled',
    'refunded'
);

CREATE TABLE orders (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number       BIGINT GENERATED ALWAYS AS IDENTITY UNIQUE,
    user_id UUID NOT NULL REFERENCES users (id),
    booking_id         UUID NOT NULL UNIQUE REFERENCES bookings (id),
    guest_first_name   TEXT NOT NULL,
    guest_last_name    TEXT NOT NULL,
    guest_phone_number TEXT NOT NULL,
    guest_email        TEXT NOT NULL,
    status             order_status NOT NULL DEFAULT 'pending',
    amount             BIGINT NOT NULL CHECK (amount > 0),
    paid_at            TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX orders_user_id_idx ON orders (user_id);

-- +goose Down
DROP TABLE orders;
DROP TYPE order_status;
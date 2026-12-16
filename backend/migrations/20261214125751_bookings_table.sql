-- +goose Up
CREATE TYPE booking_status AS ENUM (
    'pending',
    'confirmed',
    'completed',
    'cancelled',
    'expired'
);

CREATE TABLE bookings (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    status     booking_status NOT NULL DEFAULT 'pending',
    total_price BIGINT NOT NULL CHECK (total_price > 0), --sum(booking_items)
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE bookings;
DROP TYPE booking_status;
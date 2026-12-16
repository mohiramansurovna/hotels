-- +goose Up
CREATE TABLE booking_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id      UUID NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    room_id    UUID NOT NULL REFERENCES room_types (id),
    quantity        INTEGER NOT NULL CHECK (quantity > 0),
    adults          SMALLINT NOT NULL CHECK (adults >= 1),
    children        SMALLINT NOT NULL DEFAULT 0 CHECK (children >= 0),
    price_per_night BIGINT NOT NULL CHECK (price_per_night > 0),
    total_price     BIGINT NOT NULL CHECK (total_price > 0), --price_per_night*quantity*(check_out-check_in+1)
    check_in        DATE NOT NULL,
    check_out       DATE NOT NULL,
    CHECK (check_out > check_in)
);

CREATE INDEX booking_items_booking_id_idx ON booking_items (booking_id);

-- +goose Down
DROP TABLE booking_items;
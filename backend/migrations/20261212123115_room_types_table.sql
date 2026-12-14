-- +goose Up
CREATE TABLE room_types (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hotel_id          UUID NOT NULL REFERENCES hotels (id) ON DELETE CASCADE,
    name              TEXT NOT NULL,
    capacity_adults   SMALLINT NOT NULL CHECK (capacity_adults >= 1),
    capacity_children SMALLINT NOT NULL DEFAULT 0 CHECK (capacity_children >= 0),
    area_sqm          INTEGER NOT NULL CHECK (area_sqm > 0),
    beds              TEXT NOT NULL,
    amenities         TEXT[] NOT NULL DEFAULT '{}',
    photos            TEXT[] DEFAULT '{}',
    price_per_night   BIGINT NOT NULL CHECK (price_per_night > 0),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hotel_id, name)
);

CREATE INDEX room_types_hotel_id_idx ON room_types (hotel_id);
-- +goose Down
DROP TABLE room_types;

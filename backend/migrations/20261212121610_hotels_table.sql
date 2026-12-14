-- +goose Up
CREATE TABLE hotels (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name           TEXT NOT NULL,
    city           TEXT NOT NULL,
    address        TEXT NOT NULL,
    stars          SMALLINT NOT NULL CHECK (stars BETWEEN 1 AND 5),
    description    TEXT NOT NULL DEFAULT '',
    amenities      TEXT[] NOT NULL DEFAULT '{}',
    photos         TEXT[] NOT NULL DEFAULT '{}',
    check_in_time  TIME NOT NULL,
    check_out_time TIME NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX hotels_city_stars_idx ON hotels (city, stars);
CREATE INDEX hotels_amenities_idx ON hotels USING GIN (amenities);
-- +goose Down
DROP TABLE hotels;
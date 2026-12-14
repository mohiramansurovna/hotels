-- +goose Up
CREATE TABLE room_type_inventory (
    room_type_id    UUID NOT NULL REFERENCES room_types (id) ON DELETE CASCADE,
    date            DATE NOT NULL,
    total_inventory INTEGER NOT NULL CHECK (total_inventory >= 0),
    total_reserved  INTEGER NOT NULL DEFAULT 0 CHECK (total_reserved >= 0),
    PRIMARY KEY (room_type_id, date),
    CHECK (total_reserved <= total_inventory)
);
-- +goose Down

DROP TABLE room_type_inventory;

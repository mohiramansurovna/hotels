-- +goose Up
ALTER TABLE chat_sessions
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- +goose Down
ALTER TABLE chat_sessions
    ALTER COLUMN id DROP DEFAULT;

-- +goose Up
CREATE TABLE chat_messages (
  seq          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  session_id   UUID NOT NULL REFERENCES chat_sessions(id) ON DELETE CASCADE,
  role         TEXT NOT NULL CHECK (role IN ('user','assistant','tool')),
  content      TEXT NOT NULL DEFAULT '',
  tool_calls   JSONB NULL,
  tool_call_id TEXT  NULL, 
  tool_name    TEXT  NULL,
  ui           JSONB NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (role = 'assistant' OR tool_calls IS NULL),
  CHECK ((role = 'tool') = (tool_call_id IS NOT NULL))
);
CREATE INDEX chat_messages_session_seq_idx ON chat_messages (session_id, seq);

-- +goose Down
DROP TABLE chat_messages;
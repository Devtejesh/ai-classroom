CREATE TABLE IF NOT EXISTS banking_group_rooms (
 code TEXT PRIMARY KEY CHECK (length(code)=32),
 owner_id BIGINT NOT NULL,
 state JSONB NOT NULL,
 media_requested BOOLEAN NOT NULL DEFAULT FALSE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS banking_group_rooms_owner_created ON banking_group_rooms(owner_id, created_at);
CREATE TABLE IF NOT EXISTS banking_group_presence (
 code TEXT NOT NULL REFERENCES banking_group_rooms(code) ON DELETE CASCADE,
 user_id BIGINT NOT NULL,
 last_seen TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(code,user_id)
);

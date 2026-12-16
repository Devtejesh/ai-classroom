CREATE TABLE IF NOT EXISTS banking_attempts (
 id BIGSERIAL PRIMARY KEY,
 user_id BIGINT NOT NULL,
 state JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS banking_attempts_user_idx ON banking_attempts(user_id,id DESC);
CREATE TABLE IF NOT EXISTS banking_tutor_requests (
 id BIGSERIAL PRIMARY KEY,
 user_id BIGINT NOT NULL,
 cache_key TEXT NOT NULL,
 answer TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS banking_tutor_user_time_idx ON banking_tutor_requests(user_id,created_at);
CREATE INDEX IF NOT EXISTS banking_tutor_cache_idx ON banking_tutor_requests(user_id,cache_key) WHERE answer IS NOT NULL;

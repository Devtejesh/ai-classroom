-- Additive migration. No changes to users, previous attempts or Career Hub.
CREATE TABLE IF NOT EXISTS banking_schedules (
 id TEXT PRIMARY KEY,
 owner_id BIGINT NOT NULL,
 title TEXT NOT NULL,
 code_hash TEXT NOT NULL UNIQUE,
 paper JSONB NOT NULL,
 opens_at TIMESTAMPTZ NOT NULL,
 closes_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CHECK (closes_at > opens_at)
);
CREATE INDEX IF NOT EXISTS banking_schedules_owner_idx ON banking_schedules(owner_id, created_at DESC);
CREATE TABLE IF NOT EXISTS banking_schedule_attempts (
 schedule_id TEXT NOT NULL REFERENCES banking_schedules(id),
 user_id BIGINT NOT NULL,
 attempt_id BIGINT NOT NULL UNIQUE REFERENCES banking_attempts(id),
 PRIMARY KEY(schedule_id,user_id)
);

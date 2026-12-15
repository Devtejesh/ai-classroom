-- Additive only; old notices have no trustworthy first-seen timestamp.
ALTER TABLE career_hub_notices ADD COLUMN IF NOT EXISTS first_seen_at TIMESTAMPTZ;
ALTER TABLE career_hub_notices ALTER COLUMN first_seen_at SET DEFAULT NOW();
CREATE TABLE IF NOT EXISTS career_job_preferences (
 user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 preferences JSONB NOT NULL,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

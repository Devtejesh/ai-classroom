CREATE TABLE IF NOT EXISTS avatar_sessions (
    id TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mode TEXT NOT NULL CHECK (mode IN ('tutor', 'interview')),
    learning_session_id BIGINT REFERENCES learning_sessions(id) ON DELETE SET NULL,
    context JSONB NOT NULL DEFAULT '{}'::jsonb,
    playback_seconds DOUBLE PRECISION CHECK (playback_seconds >= 0),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'ended', 'expired')),
    report JSONB,
    claimed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS avatar_one_active_per_user
    ON avatar_sessions(user_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS avatar_sessions_user_created_idx
    ON avatar_sessions(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS avatar_active_expiry_idx
    ON avatar_sessions(expires_at) WHERE status = 'active';

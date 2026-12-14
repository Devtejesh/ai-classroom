-- Isolated, additive tables. No changes to existing accounts or learning data.
CREATE TABLE IF NOT EXISTS career_hub_notices (
    url TEXT PRIMARY KEY,
    source_id TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    eligibility TEXT NOT NULL DEFAULT '',
    deadline TEXT NOT NULL DEFAULT '',
    how_to_apply TEXT NOT NULL DEFAULT '',
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS career_hub_notices_checked_idx ON career_hub_notices (checked_at DESC);
CREATE TABLE IF NOT EXISTS career_hub_scan_days (
    day DATE NOT NULL,
    slot INTEGER NOT NULL,
    PRIMARY KEY(day, slot)
);

CREATE TABLE IF NOT EXISTS career_notice_details_v5 (
 url TEXT PRIMARY KEY REFERENCES career_hub_notices(url) ON DELETE CASCADE,
 details JSONB NOT NULL DEFAULT '{}'::jsonb,
 status TEXT NOT NULL,
 checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

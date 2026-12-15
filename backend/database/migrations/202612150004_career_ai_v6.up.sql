CREATE TABLE IF NOT EXISTS career_ai_attempts_v6 (
    id BIGSERIAL PRIMARY KEY,
    url TEXT NOT NULL,
    source_hash TEXT NOT NULL,
    day DATE NOT NULL,
    provider TEXT NOT NULL CHECK (provider IN ('gemini','groq')),
    state TEXT NOT NULL CHECK (state IN ('claimed','failed','success')),
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    UNIQUE(url,source_hash,day,provider)
);
CREATE INDEX IF NOT EXISTS career_ai_v6_day_idx ON career_ai_attempts_v6(day);
CREATE INDEX IF NOT EXISTS career_ai_v6_content_idx ON career_ai_attempts_v6(url,source_hash,state);

CREATE TABLE IF NOT EXISTS banking_private_papers (
 user_id BIGINT NOT NULL,
 paper_id TEXT NOT NULL,
 paper JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(user_id,paper_id)
);

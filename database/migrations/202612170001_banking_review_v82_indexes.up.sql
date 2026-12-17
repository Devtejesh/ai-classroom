-- Additive indexes for the V8.2 review cache and reservations. Existing rows are unchanged.
CREATE INDEX IF NOT EXISTS banking_review_v82_cache_idx ON banking_tutor_requests(cache_key, id DESC) WHERE cache_key LIKE 'v82:%';
CREATE INDEX IF NOT EXISTS banking_review_v82_time_idx ON banking_tutor_requests(created_at) WHERE cache_key LIKE 'v82:%';

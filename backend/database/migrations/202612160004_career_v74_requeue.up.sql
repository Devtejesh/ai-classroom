-- Re-enrich recently collected records through the existing bounded worker.
-- Preserve existing details and do not touch notices, users or credentials.
UPDATE career_notice_details_v5 d
SET checked_at = LEAST(d.checked_at, NOW() - INTERVAL '4 days')
WHERE EXISTS (SELECT 1 FROM career_hub_notices n WHERE n.url=d.url AND n.checked_at > NOW()-INTERVAL '14 days');

ALTER TABLE ai_jobs DROP CONSTRAINT IF EXISTS ai_jobs_status_check;
ALTER TABLE ai_jobs ADD CONSTRAINT ai_jobs_status_check CHECK (status IN ('queued','processing','waiting_for_quota','completed','failed','paused'));
CREATE INDEX IF NOT EXISTS ai_jobs_notes_lookup_idx ON ai_jobs(user_id,target_language,session_id) WHERE kind='notes';
-- A deleted generated note must release the existing generation slot.
CREATE OR REPLACE FUNCTION remove_generated_note_job() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  DELETE FROM ai_jobs WHERE note_id=OLD.id AND user_id=OLD.user_id AND kind='notes' AND status='completed';
  RETURN OLD;
END;
$$;
DROP TRIGGER IF EXISTS saved_notes_release_job ON saved_notes;
CREATE TRIGGER saved_notes_release_job BEFORE DELETE ON saved_notes FOR EACH ROW EXECUTE FUNCTION remove_generated_note_job();
-- Old jobs with already-deleted notes must not permanently block regeneration.
DELETE FROM ai_jobs WHERE kind='notes' AND status='completed' AND note_id IS NULL;
-- Preserve prior jobs/results; pause redundant unfinished generations so they do not burn quota.
WITH ranked AS (
 SELECT j.id, ROW_NUMBER() OVER (PARTITION BY j.user_id,s.video_id,j.target_language
 ORDER BY CASE WHEN j.status='completed' THEN 0 WHEN j.status='failed' THEN 3 WHEN j.status='paused' THEN 2 ELSE 1 END,j.id) AS position
 FROM ai_jobs j JOIN learning_sessions s ON s.id=j.session_id WHERE j.kind='notes'
)
UPDATE ai_jobs j SET status='paused',error='Duplicate legacy job; delete this job or the original before resuming',updated_at=NOW()
FROM ranked r WHERE r.id=j.id AND r.position>1 AND j.status IN ('queued','processing','waiting_for_quota');

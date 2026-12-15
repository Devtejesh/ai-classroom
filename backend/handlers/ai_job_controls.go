package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"strconv"
	"time"
)

// Serialize note requests for each user/video/language across all API instances.
// Translation requests retain their existing exact-input deduplication.
func (h *AIJobHandler) createUniqueNotes(ctx context.Context, uid int64, req aiRequest, hash, chunks string) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, err
	}
	defer tx.Rollback()
	var video string
	if err = tx.QueryRowContext(ctx, `SELECT video_id FROM learning_sessions WHERE id=$1 AND user_id=$2`, req.SessionID, uid).Scan(&video); err != nil {
		return 0, false, err
	}
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))`, fmt.Sprintf("ai-notes:%d:%s:%s", uid, video, req.Target)); err != nil {
		return 0, false, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT j.id FROM ai_jobs j JOIN learning_sessions s ON s.id=j.session_id WHERE j.user_id=$1 AND s.user_id=$1 AND s.video_id=$2 AND j.kind='notes' AND j.target_language=$3 ORDER BY CASE WHEN j.status='completed' THEN 0 WHEN j.status='failed' THEN 2 ELSE 1 END,j.id LIMIT 1`, uid, video, req.Target).Scan(&id)
	if err == nil {
		return id, true, tx.Commit()
	}
	if err != sql.ErrNoRows {
		return 0, false, err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO ai_jobs(user_id,session_id,kind,source_language,target_language,input_hash,chunks) SELECT $1,id,'notes',$3,$4,$5,$6::jsonb FROM learning_sessions WHERE id=$2 AND user_id=$1 RETURNING id`, uid, req.SessionID, req.Source, req.Target, hash, chunks).Scan(&id)
	if err != nil {
		return 0, false, err
	}
	return id, false, tx.Commit()
}
func jobControlIdentity(c *gin.Context) (int64, int64, bool) {
	uid, ok := getLearningUserID(c)
	if !ok {
		c.JSON(401, gin.H{"error": "unauthorized"})
		return 0, 0, false
	}
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil || id <= 0 {
		c.JSON(400, gin.H{"error": "invalid job ID"})
		return 0, 0, false
	}
	return uid, id, true
}
func (h *AIJobHandler) Control(c *gin.Context) {
	uid, id, ok := jobControlIdentity(c)
	if !ok {
		return
	}
	var req struct {
		Action string `json:"action"`
	}
	if c.ShouldBindJSON(&req) != nil || (req.Action != "pause" && req.Action != "resume") {
		c.JSON(400, gin.H{"error": "invalid action"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	tx, e := h.DB.BeginTx(ctx, nil)
	if e != nil {
		c.JSON(503, gin.H{"error": "queue busy"})
		return
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		c.JSON(503, gin.H{"error": "queue busy"})
		return
	}
	var status string
	e = tx.QueryRowContext(ctx, `SELECT status FROM ai_jobs WHERE id=$1 AND user_id=$2 FOR UPDATE`, id, uid).Scan(&status)
	if e == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "job not found"})
		return
	}
	if e != nil {
		c.JSON(409, gin.H{"error": "Current chunk is running; try again when it finishes"})
		return
	}
	if req.Action == "pause" && (status == "queued" || status == "processing" || status == "waiting_for_quota") {
		_, e = tx.ExecContext(ctx, `UPDATE ai_jobs SET status='paused',updated_at=NOW() WHERE id=$1 AND user_id=$2`, id, uid)
		status = "paused"
	} else if req.Action == "resume" && status == "paused" {
		// Legacy duplicate jobs remain visible but must not resume alongside another copy.
		var kind, video, target string
		e = tx.QueryRowContext(ctx, `SELECT j.kind,s.video_id,j.target_language FROM ai_jobs j JOIN learning_sessions s ON s.id=j.session_id WHERE j.id=$1 AND j.user_id=$2 AND s.user_id=$2`, id, uid).Scan(&kind, &video, &target)
		if e != nil {
			c.JSON(503, gin.H{"error": "could not verify job identity"})
			return
		}
		if kind == "notes" {
			if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))`, fmt.Sprintf("ai-notes:%d:%s:%s", uid, video, target)); e != nil {
				c.JSON(409, gin.H{"error": "queue busy; retry shortly"})
				return
			}
			var duplicate bool
			e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ai_jobs j JOIN learning_sessions s ON s.id=j.session_id WHERE j.user_id=$1 AND s.user_id=$1 AND s.video_id=$2 AND j.kind='notes' AND j.target_language=$3 AND j.id<>$4 AND j.status IN ('queued','processing','waiting_for_quota','completed'))`, uid, video, target, id).Scan(&duplicate)
			if e != nil {
				c.JSON(503, gin.H{"error": "could not check duplicate jobs"})
				return
			}
			if duplicate {
				c.JSON(409, gin.H{"error": "Another copy already exists. Delete the duplicate or original before resuming."})
				return
			}
		}
		// Preserve provider retry time and completed chunks.
		_, e = tx.ExecContext(ctx, `UPDATE ai_jobs SET status='queued',dispatch_until=NOW(),updated_at=NOW() WHERE id=$1 AND user_id=$2`, id, uid)
		status = "queued"
	} else if !(req.Action == "pause" && status == "paused") {
		c.JSON(409, gin.H{"error": "Job state changed; refresh and try again"})
		return
	}
	if e != nil || tx.Commit() != nil {
		c.JSON(503, gin.H{"error": "could not update job"})
		return
	}
	c.JSON(200, gin.H{"status": status})
}
func (h *AIJobHandler) Delete(c *gin.Context) {
	uid, id, ok := jobControlIdentity(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	tx, e := h.DB.BeginTx(ctx, nil)
	if e != nil {
		c.JSON(503, gin.H{"error": "queue busy"})
		return
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		c.JSON(503, gin.H{"error": "queue busy"})
		return
	}
	var note sql.NullInt64
	e = tx.QueryRowContext(ctx, `DELETE FROM ai_jobs WHERE id=$1 AND user_id=$2 RETURNING note_id`, id, uid).Scan(&note)
	if e == sql.ErrNoRows {
		c.JSON(404, gin.H{"error": "job not found"})
		return
	}
	if e != nil {
		c.JSON(409, gin.H{"error": "Current chunk is running; retry after it finishes"})
		return
	}
	if note.Valid {
		_, e = tx.ExecContext(ctx, `DELETE FROM saved_notes WHERE id=$1 AND user_id=$2`, note.Int64, uid)
		if e != nil {
			c.JSON(503, gin.H{"error": "could not delete note"})
			return
		}
	}
	if tx.Commit() != nil {
		c.JSON(503, gin.H{"error": "could not delete job"})
		return
	}
	c.JSON(200, gin.H{"status": "deleted"})
}

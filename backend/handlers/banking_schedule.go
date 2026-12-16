package handlers

import (
	"ai-classroom/backend/banking"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"time"
)

func scheduleSecret() (string, error) {
	b := make([]byte, 16)
	_, e := rand.Read(b)
	return hex.EncodeToString(b), e
}
func scheduleHash(s string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(s)))))
}

// Existing authenticated accounts may organize a private cohort. This is not verified institutional accreditation.
func registerBankingSchedules(g *gin.RouterGroup, db *sql.DB) {
	g.POST("/scheduled", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req struct {
			PaperID string    `json:"paper_id"`
			Title   string    `json:"title"`
			Opens   time.Time `json:"opens_at"`
			Closes  time.Time `json:"closes_at"`
			Rights  bool      `json:"rights_confirmed"`
		}
		if c.ShouldBindJSON(&req) != nil || !req.Rights || strings.TrimSpace(req.Title) == "" || len(req.Title) > 160 || req.PaperID == "" {
			c.JSON(400, gin.H{"error": "Choose an owned paper, title, dates and confirm permission to share"})
			return
		}
		now := time.Now().UTC()
		if req.Opens.Before(now.Add(-5*time.Minute)) || !req.Closes.After(now) || !req.Closes.After(req.Opens) || req.Closes.After(now.Add(30*24*time.Hour)) {
			c.JSON(400, gin.H{"error": "Choose a valid examination window within the next 30 days"})
			return
		}
		user := c.GetInt64("user_id")
		ctx := c.Request.Context()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			c.JSON(503, gin.H{"error": "Schedule storage unavailable"})
			return
		}
		defer tx.Rollback()
		if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('banking-schedule-owner'),hashtext($1))", fmt.Sprint(user)); e != nil {
			c.JSON(503, gin.H{"error": "Schedule storage unavailable"})
			return
		}
		var raw []byte
		var p banking.Paper
		e = tx.QueryRowContext(ctx, "SELECT paper FROM banking_private_papers WHERE user_id=$1 AND paper_id=$2", user, req.PaperID).Scan(&raw)
		if e == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "Owned private paper not found"})
			return
		}
		if e != nil || json.Unmarshal(raw, &p) != nil || banking.ValidatePrivate(p) != nil {
			c.JSON(422, gin.H{"error": "Paper unavailable or invalid"})
			return
		}
		if req.Closes.Sub(req.Opens) < time.Duration(p.Duration)*time.Second {
			c.JSON(400, gin.H{"error": "Scheduled window must be at least the paper duration"})
			return
		}
		var count int
		if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM banking_schedules WHERE owner_id=$1 AND closes_at>NOW()", user).Scan(&count); e != nil || count >= 20 {
			c.JSON(409, gin.H{"error": "Maximum 20 active schedules or storage unavailable"})
			return
		}
		id, e := scheduleSecret()
		if e != nil {
			c.JSON(503, gin.H{"error": "Could not generate schedule"})
			return
		}
		code, e := scheduleSecret()
		if e != nil {
			c.JSON(503, gin.H{"error": "Could not generate access code"})
			return
		}
		p.ID = "scheduled-" + id
		p.Title = strings.TrimSpace(req.Title)
		p.OrganizerID = user
		p.CloseAt = &req.Closes
		p.Kind = "scheduled"
		raw, e = json.Marshal(p)
		if e != nil {
			c.JSON(503, gin.H{"error": "Paper serialization failed"})
			return
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO banking_schedules(id,owner_id,title,code_hash,paper,opens_at,closes_at) VALUES($1,$2,$3,$4,$5::jsonb,$6,$7)", id, user, p.Title, scheduleHash(code), string(raw), req.Opens, req.Closes); e != nil || tx.Commit() != nil {
			c.JSON(503, gin.H{"error": "Schedule could not be created"})
			return
		}
		c.JSON(201, gin.H{"id": id, "code": code, "title": p.Title, "opens_at": req.Opens, "closes_at": req.Closes})
	})
	g.GET("/scheduled", func(c *gin.Context) {
		rows, e := db.QueryContext(c.Request.Context(), `SELECT s.id,s.title,s.opens_at,s.closes_at,(SELECT count(*) FROM banking_schedule_attempts x WHERE x.schedule_id=s.id) FROM banking_schedules s WHERE s.owner_id=$1 ORDER BY s.created_at DESC LIMIT 100`, c.GetInt64("user_id"))
		if e != nil {
			c.JSON(503, gin.H{"error": "Schedules unavailable"})
			return
		}
		defer rows.Close()
		out := []gin.H{}
		for rows.Next() {
			var id, title string
			var opens, closes time.Time
			var count int
			if e = rows.Scan(&id, &title, &opens, &closes, &count); e != nil {
				c.JSON(503, gin.H{"error": "Schedules unavailable"})
				return
			}
			out = append(out, gin.H{"id": id, "title": title, "opens_at": opens, "closes_at": closes, "participants": count})
		}
		if rows.Err() != nil {
			c.JSON(503, gin.H{"error": "Schedules unavailable"})
			return
		}
		c.JSON(200, out)
	})
	g.POST("/scheduled/join", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req struct {
			Code string `json:"code"`
		}
		if c.ShouldBindJSON(&req) != nil || len(strings.TrimSpace(req.Code)) != 32 {
			c.JSON(400, gin.H{"error": "Enter the 32-character examination code"})
			return
		}
		if _, e := hex.DecodeString(strings.TrimSpace(req.Code)); e != nil {
			c.JSON(400, gin.H{"error": "Invalid examination code"})
			return
		}
		ctx := c.Request.Context()
		user := c.GetInt64("user_id")
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			c.JSON(503, gin.H{"error": "Schedule unavailable"})
			return
		}
		defer tx.Rollback()
		var sid string
		var raw []byte
		var opens, closes time.Time
		var owner int64
		e = tx.QueryRowContext(ctx, "SELECT id,paper,opens_at,closes_at,owner_id FROM banking_schedules WHERE code_hash=$1 FOR SHARE", scheduleHash(req.Code)).Scan(&sid, &raw, &opens, &closes, &owner)
		if e == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "Exam code not found"})
			return
		}
		if e != nil {
			c.JSON(503, gin.H{"error": "Schedule unavailable"})
			return
		}
		if owner == user {
			c.JSON(403, gin.H{"error": "Organizer cannot sit their own scheduled exam. Use personal practice or a separate student account."})
			return
		}
		if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1),hashtext($2))", "banking-schedule-"+sid, fmt.Sprint(user)); e != nil {
			c.JSON(503, gin.H{"error": "Schedule unavailable"})
			return
		}
		// Once enrolled, return the same attempt even after close (read-only when submitted).
		var aid int64
		var a banking.Attempt
		e = tx.QueryRowContext(ctx, `SELECT a.id,a.state FROM banking_schedule_attempts x JOIN banking_attempts a ON a.id=x.attempt_id WHERE x.schedule_id=$1 AND x.user_id=$2 AND a.user_id=$2 FOR UPDATE OF a`, sid, user).Scan(&aid, &raw)
		now := time.Now().UTC()
		if e == nil {
			if json.Unmarshal(raw, &a) != nil {
				c.JSON(503, gin.H{"error": "Attempt unavailable"})
				return
			}
			if !now.Before(a.Deadline) {
				a.Submitted = true
				raw, _ = json.Marshal(a)
				if _, e = tx.ExecContext(ctx, "UPDATE banking_attempts SET state=$1::jsonb WHERE id=$2", string(raw), aid); e != nil {
					c.JSON(503, gin.H{"error": "Attempt unavailable"})
					return
				}
			}
			if tx.Commit() != nil {
				c.JSON(503, gin.H{"error": "Attempt unavailable"})
				return
			}
			out := gin.H{"id": aid, "attempt": a.Public()}
			if a.Submitted && !now.Before(closes) {
				out["result"] = a.Result()
			}
			c.JSON(200, out)
			return
		}
		if e != sql.ErrNoRows {
			c.JSON(503, gin.H{"error": "Attempt unavailable"})
			return
		}
		if now.Before(opens) || !now.Before(closes) {
			c.JSON(409, gin.H{"error": "Exam is not open", "opens_at": opens, "closes_at": closes})
			return
		}
		// Re-read snapshot after the attempt lookup (a no-row scan is not used as paper data).
		if e = tx.QueryRowContext(ctx, "SELECT paper FROM banking_schedules WHERE id=$1", sid).Scan(&raw); e != nil {
			c.JSON(503, gin.H{"error": "Paper unavailable"})
			return
		}
		var p banking.Paper
		if json.Unmarshal(raw, &p) != nil {
			c.JSON(503, gin.H{"error": "Paper unavailable"})
			return
		}
		p.CloseAt = &closes
		deadline := now.Add(time.Duration(p.Duration) * time.Second)
		if deadline.After(closes) {
			deadline = closes
		}
		a = banking.Attempt{Paper: p, Answers: map[string]int{}, Deadline: deadline}
		raw, _ = json.Marshal(a)
		if e = tx.QueryRowContext(ctx, "INSERT INTO banking_attempts(user_id,state) VALUES($1,$2::jsonb) RETURNING id", user, string(raw)).Scan(&aid); e != nil {
			c.JSON(503, gin.H{"error": "Unable to start exam"})
			return
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO banking_schedule_attempts(schedule_id,user_id,attempt_id) VALUES($1,$2,$3)", sid, user, aid); e != nil || tx.Commit() != nil {
			c.JSON(503, gin.H{"error": "Unable to start exam"})
			return
		}
		c.JSON(201, gin.H{"id": aid, "attempt": a.Public()})
	})
	g.GET("/scheduled/:scheduleID/results", func(c *gin.Context) {
		ctx := c.Request.Context()
		sid := c.Param("scheduleID")
		var closes time.Time
		e := db.QueryRowContext(ctx, "SELECT closes_at FROM banking_schedules WHERE id=$1 AND owner_id=$2", sid, c.GetInt64("user_id")).Scan(&closes)
		if e == sql.ErrNoRows {
			c.JSON(404, gin.H{"error": "Schedule not found"})
			return
		}
		if e != nil {
			c.JSON(503, gin.H{"error": "Results unavailable"})
			return
		}
		if time.Now().Before(closes) {
			c.JSON(409, gin.H{"error": "Results unlock after the examination window closes"})
			return
		}
		rows, e := db.QueryContext(ctx, `SELECT x.user_id,a.id,a.state FROM banking_schedule_attempts x JOIN banking_attempts a ON a.id=x.attempt_id WHERE x.schedule_id=$1 ORDER BY a.id LIMIT 1000`, sid)
		if e != nil {
			c.JSON(503, gin.H{"error": "Results unavailable"})
			return
		}
		defer rows.Close()
		out := []gin.H{}
		for rows.Next() {
			var uid, id int64
			var raw []byte
			var a banking.Attempt
			if e = rows.Scan(&uid, &id, &raw); e != nil || json.Unmarshal(raw, &a) != nil {
				c.JSON(503, gin.H{"error": "Results unavailable"})
				return
			}
			r := a.Result()
			out = append(out, gin.H{"user_id": uid, "attempt_id": id, "score": r.Score, "correct": r.Correct, "wrong": r.Wrong, "skipped": r.Skipped, "ungraded": r.Ungraded, "warnings": a.Warnings})
		}
		if rows.Err() != nil {
			c.JSON(503, gin.H{"error": "Results unavailable"})
			return
		}
		c.JSON(200, out)
	})
}

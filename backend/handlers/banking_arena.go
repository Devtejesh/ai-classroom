package handlers

import (
	"ai-classroom/backend/banking"
	"database/sql"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func RegisterBankingArenaRoutes(g *gin.RouterGroup, db *sql.DB) {
	imported, err := banking.LoadPapers(os.Getenv("BANKING_PAPERS_PATH"))
	if err != nil {
		log.Printf("Banking Arena: external catalogue rejected: %v", err)
	}
	catalogue := append(banking.Catalogue(), imported...)

	g.Use(func(c *gin.Context) {
		v, ok := c.Get("user_id")
		id, valid := v.(int64)
		if !ok || !valid || id <= 0 {
			c.AbortWithStatusJSON(401, gin.H{"error": "Authentication required"})
			return
		}
		c.Next()
	})
	registerBankingUploads(g, db)
	registerBankingSchedules(g, db)
	registerBankingGroups(g, db, catalogue)
	g.GET("/papers", func(c *gin.Context) {
		out := []gin.H{}
		for _, p := range catalogue {
			out = append(out, gin.H{"id": p.ID, "exam": p.Exam, "stage": p.Stage, "level": p.Level, "duration": p.Duration, "count": len(p.Questions), "source": p.Source, "kind": p.Kind, "year": p.Year, "shift": p.Shift, "title": p.Title})
		}
		// Do not load every private paper's question and image payload just to list metadata.
		rows, e := db.QueryContext(c.Request.Context(), `SELECT paper_id, paper->>'exam',paper->>'stage',paper->>'level',paper->>'duration',jsonb_array_length(paper->'questions'),paper->>'source',COALESCE(paper->>'title','') FROM banking_private_papers WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, c.GetInt64("user_id"))
		if e != nil {
			c.JSON(503, gin.H{"error": "Paper library unavailable"})
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id, exam, stage, level, source, title string
			var duration, count int
			if e = rows.Scan(&id, &exam, &stage, &level, &duration, &count, &source, &title); e != nil {
				c.JSON(503, gin.H{"error": "Paper library unavailable"})
				return
			}
			out = append(out, gin.H{"id": id, "exam": exam, "stage": stage, "level": level, "duration": duration, "count": count, "source": source, "kind": "private_upload", "title": title})
		}
		if rows.Err() != nil {
			c.JSON(503, gin.H{"error": "Paper library unavailable"})
			return
		}

		c.JSON(200, out)
	})
	g.POST("/attempts", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req struct {
			PaperID string `json:"paper_id"`
		}
		if c.ShouldBindJSON(&req) != nil {
			c.JSON(400, gin.H{"error": "Invalid paper"})
			return
		}
		ps := catalogue
		if strings.HasPrefix(req.PaperID, "private-") {
			var raw []byte
			var p banking.Paper
			e := db.QueryRowContext(c.Request.Context(), "SELECT paper FROM banking_private_papers WHERE user_id=$1 AND paper_id=$2", c.GetInt64("user_id"), req.PaperID).Scan(&raw)
			if e == sql.ErrNoRows {
				c.JSON(404, gin.H{"error": "Paper not found"})
				return
			}
			if e != nil || json.Unmarshal(raw, &p) != nil {
				c.JSON(503, gin.H{"error": "Paper unavailable"})
				return
			}
			ps = []banking.Paper{p}
		}

		for _, p := range ps {
			if p.ID != req.PaperID {
				continue
			}
			// Copy imported option slices before shuffling; catalogue is immutable across requests.
			encoded, _ := json.Marshal(p)
			var snapshot banking.Paper
			if json.Unmarshal(encoded, &snapshot) != nil || (p.Kind != "private_upload" && banking.ShuffleOptions(&snapshot) != nil) {
				c.JSON(503, gin.H{"error": "Unable to prepare paper"})
				return
			}
			a := banking.Attempt{Paper: snapshot, Answers: map[string]int{}, Deadline: time.Now().UTC().Add(time.Duration(p.Duration) * time.Second)}
			b, _ := json.Marshal(a)
			var id int64
			if db.QueryRowContext(c.Request.Context(), "INSERT INTO banking_attempts(user_id,state) VALUES($1,$2::jsonb) RETURNING id", c.GetInt64("user_id"), string(b)).Scan(&id) != nil {
				c.JSON(503, gin.H{"error": "Banking migration required or database unavailable"})
				return
			}
			c.JSON(201, gin.H{"id": id, "attempt": a.Public()})
			return
		}
		c.JSON(404, gin.H{"error": "Paper not found"})
	})
	handle := func(action string) gin.HandlerFunc {
		return func(c *gin.Context) {
			id, e := strconv.ParseInt(c.Param("id"), 10, 64)
			if e != nil || id <= 0 {
				c.JSON(400, gin.H{"error": "Invalid attempt"})
				return
			}
			ctx := c.Request.Context()
			tx, e := db.BeginTx(ctx, nil)
			if e != nil {
				c.JSON(503, gin.H{"error": "Database unavailable"})
				return
			}
			defer tx.Rollback()
			var raw []byte
			e = tx.QueryRowContext(ctx, "SELECT state FROM banking_attempts WHERE id=$1 AND user_id=$2 FOR UPDATE", id, c.GetInt64("user_id")).Scan(&raw)
			if e == sql.ErrNoRows {
				c.JSON(404, gin.H{"error": "Attempt not found"})
				return
			}
			var a banking.Attempt
			if e != nil || json.Unmarshal(raw, &a) != nil {
				c.JSON(503, gin.H{"error": "Attempt unavailable"})
				return
			}
			now := time.Now().UTC()
			if !now.Before(a.Deadline) {
				a.Submitted = true
			}
			switch action {
			case "answer":
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
				var r struct {
					ID     string `json:"question_id"`
					Option *int   `json:"option"`
				}
				if c.ShouldBindJSON(&r) != nil || r.Option == nil {
					c.JSON(400, gin.H{"error": "Invalid answer"})
					return
				}
				if e = a.Save(r.ID, *r.Option, now); e != nil {
					c.JSON(409, gin.H{"error": e.Error()})
					return
				}
			case "submit":
				a.Submitted = true
			case "warning":
				if !a.Submitted && a.Warnings < 1000 {
					a.Warnings++
				}
			}
			b, _ := json.Marshal(a)
			if _, e = tx.ExecContext(ctx, "UPDATE banking_attempts SET state=$1::jsonb WHERE id=$2", string(b), id); e != nil {
				c.JSON(503, gin.H{"error": "Save failed"})
				return
			}
			if tx.Commit() != nil {
				c.JSON(503, gin.H{"error": "Save failed"})
				return
			}
			public := a.Public()
			if action == "answer" || action == "warning" {
				delete(public, "images")
			}
			out := gin.H{"id": id, "attempt": public}
			if a.Submitted && (a.Paper.CloseAt == nil || !now.Before(*a.Paper.CloseAt)) {
				out["result"] = a.Result()
			}
			c.JSON(200, out)
		}
	}
	g.GET("/attempts/:id", handle("get"))
	g.PUT("/attempts/:id/answer", handle("answer"))
	g.POST("/attempts/:id/submit", handle("submit"))
	g.POST("/attempts/:id/warning", handle("warning"))
	g.GET("/attempts/:id/practice", bankingPractice(db))
	g.POST("/attempts/:id/tutor", bankingTutor(db))
	g.POST("/attempts/:id/review-tutor", bankingReviewV82(db))
}

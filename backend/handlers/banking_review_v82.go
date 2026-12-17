package handlers

import (
	"ai-classroom/backend/banking"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const reviewPrefix = "v82:"

type reviewInput struct {
	QuestionID string `json:"question_id"`
	Mode       string `json:"mode"`
	Language   string `json:"language"`
	Doubt      string `json:"doubt"`
}
type reviewPayload struct {
	Question     string   `json:"question"`
	Options      []string `json:"options"`
	SourceAnswer string   `json:"source_answer"`
	Stored       string   `json:"stored"`
	Mode         string   `json:"mode"`
	Language     string   `json:"language"`
	Doubt        string   `json:"doubt"`
}

func reviewHasStored(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && !strings.EqualFold(s, "No reviewed explanation supplied.")
}
func reviewLimit(name string, def, max int) int {
	n, e := strconv.Atoi(os.Getenv(name))
	if e != nil || n < 1 || n > max {
		return def
	}
	return n
}
func reviewCacheKey(a banking.Attempt, q banking.Question, p reviewPayload, user int64) string {
	// Generic explanations are reused only within the same authorized paper and identical question content.
	// Doubts are private, even when the paper is shared. Option order is retained in the fingerprint.
	scope := int64(0)
	if p.Doubt != "" {
		scope = user
	}
	raw, _ := json.Marshal(struct {
		Paper   string
		ID      string
		Scope   int64
		Payload reviewPayload
	}{a.Paper.ID, q.ID, scope, p})
	return fmt.Sprintf("%s%x", reviewPrefix, sha256.Sum256(raw))
}
func reviewURL() (string, error) {
	s := os.Getenv("BANKING_TUTOR_URL")
	u, e := url.Parse(s)
	if e != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/tutor") {
		return "", fmt.Errorf("invalid tutor endpoint")
	}
	u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/tutor") + "/banking/review-tutor"
	u.RawPath = ""
	return u.String(), nil
}
func bankingReviewV82(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, ok := bankingReviewed(c, db)
		if !ok {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var r reviewInput
		if c.ShouldBindJSON(&r) != nil || len(r.Doubt) > 500 || (r.Mode != "solution" && r.Mode != "concept" && r.Mode != "shortcut" && r.Mode != "doubt") || (r.Language != "en" && r.Language != "te" && r.Language != "hi") {
			c.JSON(400, gin.H{"error": "Invalid question, explanation mode or language"})
			return
		}
		r.Doubt = strings.TrimSpace(r.Doubt)
		if r.Mode == "doubt" && r.Doubt == "" {
			c.JSON(400, gin.H{"error": "Enter your doubt first"})
			return
		}
		if r.Mode != "doubt" {
			r.Doubt = ""
		}
		var q banking.Question
		for _, v := range a.Paper.Questions {
			if v.ID == r.QuestionID {
				q = v
				break
			}
		}
		if q.ID == "" {
			c.JSON(404, gin.H{"error": "Question not found in this attempt"})
			return
		}
		if r.Mode == "solution" && r.Language == "en" && reviewHasStored(q.Explanation) {
			c.JSON(200, gin.H{"answer": q.Explanation, "source": "Stored paper explanation", "cached": true})
			return
		}
		if len(a.Paper.Images[q.ID]) > 0 {
			c.JSON(422, gin.H{"error": "This question contains a source image. The text-only tutor cannot safely solve it. Use the displayed diagram and any source answer."})
			return
		}
		keyAnswer := "No source key; ungraded. Any answer is a suggestion, not a verified key."
		if q.Correct >= 0 && q.Correct < len(q.Options) {
			keyAnswer = q.Options[q.Correct]
		}
		stored := q.Explanation
		if !reviewHasStored(stored) {
			stored = ""
		}
		p := reviewPayload{q.Text, q.Options, keyAnswer, stored, r.Mode, r.Language, r.Doubt}
		raw, _ := json.Marshal(p)
		if len(raw) > 6000 {
			c.JSON(422, gin.H{"error": "This question or shared passage exceeds the current tutor context limit. Its full text is still available in review."})
			return
		}
		user := c.GetInt64("user_id")
		key := reviewCacheKey(a, q, p, user)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 35*time.Second)
		defer cancel()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			c.JSON(503, gin.H{"error": "Tutor temporarily unavailable"})
			return
		}
		defer tx.Rollback()
		// Lock reservations briefly, never hold a transaction during an external API request.
		if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('banking-review-v82'))"); e != nil {
			c.JSON(503, gin.H{"error": "Tutor temporarily unavailable"})
			return
		}
		var answer string
		e = tx.QueryRowContext(ctx, "SELECT answer FROM banking_tutor_requests WHERE cache_key LIKE 'v82:%' AND cache_key=$1 AND answer IS NOT NULL ORDER BY id DESC LIMIT 1", key).Scan(&answer)
		if e == nil {
			c.JSON(200, gin.H{"answer": answer, "source": "Cached AI explanation (not independently verified)", "cached": true})
			return
		}
		if e != sql.ErrNoRows {
			c.JSON(503, gin.H{"error": "Tutor cache unavailable"})
			return
		}
		var pending bool
		if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM banking_tutor_requests WHERE cache_key LIKE 'v82:%' AND cache_key=$1 AND answer IS NULL AND created_at>now()-interval '90 seconds')", key).Scan(&pending); e != nil {
			c.JSON(503, gin.H{"error": "Tutor temporarily unavailable"})
			return
		}
		if pending {
			c.JSON(409, gin.H{"error": "A solution is being generated. Try again in a moment."})
			return
		}
		secret := os.Getenv("BANKING_REVIEW_SECRET")
		endpoint, e := reviewURL()
		if os.Getenv("BANKING_AI_TUTOR_ENABLED") != "true" || len(secret) < 32 || e != nil {
			c.JSON(503, gin.H{"error": "New AI explanations are not configured; stored solutions remain available."})
			return
		}
		var personal, global, active int
		if e = tx.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE user_id=$1),count(*) FROM banking_tutor_requests WHERE cache_key LIKE 'v82:%' AND created_at>=date_trunc('day',now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'`, user).Scan(&personal, &global); e != nil {
			c.JSON(503, gin.H{"error": "Tutor quota unavailable"})
			return
		}
		if personal >= reviewLimit("BANKING_REVIEW_USER_DAILY", 5, 100) || global >= reviewLimit("BANKING_REVIEW_GLOBAL_DAILY", 40, 10000) {
			c.JSON(429, gin.H{"error": "Daily new-explanation allowance reached. Cached and source explanations are still available."})
			return
		}
		if e = tx.QueryRowContext(ctx, "SELECT count(*) FROM banking_tutor_requests WHERE cache_key LIKE 'v82:%' AND cache_key NOT LIKE 'v82:failed:%' AND answer IS NULL AND created_at>now()-interval '45 seconds'").Scan(&active); e != nil {
			c.JSON(503, gin.H{"error": "Tutor temporarily unavailable"})
			return
		}
		if active >= reviewLimit("BANKING_REVIEW_CONCURRENT", 2, 8) {
			c.JSON(429, gin.H{"error": "Tutor is busy. Try again shortly."})
			return
		}
		var id int64
		if e = tx.QueryRowContext(ctx, "INSERT INTO banking_tutor_requests(user_id,cache_key) VALUES($1,$2) RETURNING id", user, key).Scan(&id); e != nil || tx.Commit() != nil {
			c.JSON(503, gin.H{"error": "Tutor temporarily unavailable"})
			return
		}
		// Failed reservations count toward quota; change their key so they no longer occupy an active slot.
		success := false
		defer func() {
			if !success {
				cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
				defer stop()
				_, _ = db.ExecContext(cleanup, "UPDATE banking_tutor_requests SET cache_key=$1 WHERE id=$2 AND answer IS NULL", fmt.Sprintf("v82:failed:%d", id), id)
			}
		}()
		// Failed rows are excluded from active slot checks below by the explicit prefix in queries.
		req, e := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(raw))
		if e != nil {
			c.JSON(503, gin.H{"error": "Tutor endpoint unavailable"})
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+secret)
		client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, e := client.Do(req)
		if e != nil {
			c.JSON(503, gin.H{"error": "AI tutor unavailable. Source answers remain available."})
			return
		}
		defer resp.Body.Close()
		var output struct {
			Answer string `json:"answer"`
		}
		if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&output) != nil || strings.TrimSpace(output.Answer) == "" || len(output.Answer) > 16000 {
			c.JSON(503, gin.H{"error": "AI tutor could not generate a reliable response within its limits. Try later."})
			return
		}
		if _, e = db.ExecContext(ctx, "UPDATE banking_tutor_requests SET answer=$1 WHERE id=$2", output.Answer, id); e != nil {
			c.JSON(503, gin.H{"error": "Solution could not be saved. Try later."})
			return
		}
		success = true
		c.JSON(200, gin.H{"answer": output.Answer, "source": "AI explanation (not independently verified)", "cached": false})
	}
}

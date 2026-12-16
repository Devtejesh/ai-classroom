package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"ai-classroom/backend/services"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

const maxAvatarBody = 1024 * 1024
const maxTranscriptChars = 200000

var avatarIDPattern = regexp.MustCompile(`^[a-f0-9]{32}$`)

type AvatarHandler struct {
	db             *sql.DB
	livekit        *services.LiveKitService
	internalSecret string
}

func NewAvatarHandler(db *sql.DB) *AvatarHandler {
	lk, err := services.NewLiveKitServiceFromEnv()
	secret := os.Getenv("AVATAR_INTERNAL_SECRET")
	if err != nil || len(secret) < 32 {
		slog.Info("Avatar integration disabled until LiveKit and internal secret are configured")
		lk = nil
	}
	return &AvatarHandler{db: db, livekit: lk, internalSecret: secret}
}

type avatarSegment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}
type avatarPreferences struct {
	Role            string `json:"role"`
	Experience      string `json:"experience"`
	Difficulty      string `json:"difficulty"`
	MaxQuestions    int    `json:"max_questions"`
	CustomRole      string `json:"custom_role"`
	Round           string `json:"round"`
	Company         string `json:"company"`
	ResumeText      string `json:"resume_text"`
	DurationMinutes int    `json:"duration_minutes"`
}
type avatarCreateRequest struct {
	Mode              string             `json:"mode"`
	LearningSessionID int64              `json:"learning_session_id"`
	Segments          []avatarSegment    `json:"segments"`
	CurrentTimestamp  *float64           `json:"current_timestamp"`
	Interview         *avatarPreferences `json:"interview"`
}

func validTimestamp(t *float64) bool {
	return t == nil || (*t >= 0 && !math.IsNaN(*t) && !math.IsInf(*t, 0) && *t <= 604800)
}
func validPreferences(p *avatarPreferences) bool {
	if p == nil || p.MaxQuestions < 1 || p.MaxQuestions > 30 {
		return false
	}
	roles := map[string]bool{"go_backend_engineer": true, "python_backend_engineer": true, "java_fullstack_engineer": true, "ai_engineer": true, "llm_engineer": true, "generative_ai_engineer": true, "machine_learning_engineer": true}
	if p.CustomRole != "" && p.Role != "custom" {
		return false
	}
	if p.Role == "custom" && strings.TrimSpace(p.CustomRole) == "" {
		return false
	}
	if len(p.CustomRole) > 100 || len([]rune(p.Company)) > 100 || len([]rune(p.ResumeText)) > 6000 {
		return false
	}
	if p.Round != "" && p.Round != "screening" && p.Round != "technical" && p.Round != "hr" {
		return false
	}
	if p.DurationMinutes != 0 && (p.DurationMinutes < 3 || p.DurationMinutes > 10 || p.MaxQuestions > 5) {
		return false
	}
	return (roles[p.Role] || p.Role == "custom") && (p.Experience == "fresher" || p.Experience == "intermediate" || p.Experience == "experienced") && (p.Difficulty == "easy" || p.Difficulty == "medium" || p.Difficulty == "hard")
}
func validateSegments(segments []avatarSegment) bool {
	if len(segments) == 0 || len(segments) > 12000 {
		return false
	}
	total := 0
	for _, s := range segments {
		if !validTimestamp(&s.Start) || !validTimestamp(&s.End) || s.End < s.Start || !utf8.ValidString(s.Text) {
			return false
		}
		total += len(s.Text)
		if total > maxTranscriptChars || len(s.Text) > 12000 {
			return false
		}
	}
	return total > 0
}
func bindAvatar(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBody)
	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(400, gin.H{"error": "Invalid or oversized avatar request"})
		return false
	}
	return true
}
func (h *AvatarHandler) enabled(c *gin.Context) bool {
	if h.livekit == nil {
		c.JSON(503, gin.H{"error": "Avatar service is not configured"})
		return false
	}
	return true
}
func (h *AvatarHandler) InternalAuth(c *gin.Context) {
	if !h.enabled(c) {
		c.Abort()
		return
	}
	header := c.GetHeader("Authorization")
	actual := strings.TrimPrefix(header, "Bearer ")
	if !strings.HasPrefix(header, "Bearer ") || len(h.internalSecret) < 32 || subtle.ConstantTimeCompare([]byte(actual), []byte(h.internalSecret)) != 1 {
		c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized service"})
		return
	}
	c.Next()
}
func avatarError(c *gin.Context, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Avatar session not found or inactive"})
		return
	}
	slog.Error("Avatar database operation failed", "error", err)
	c.JSON(500, gin.H{"error": "Avatar session operation failed"})
}
func avatarUser(c *gin.Context) (int64, bool) {
	id, ok := getLearningUserID(c)
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
	}
	return id, ok
}
func avatarID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if !avatarIDPattern.MatchString(id) {
		c.JSON(404, gin.H{"error": "Avatar session not found"})
		return "", false
	}
	return id, true
}

func (h *AvatarHandler) Create(c *gin.Context) {
	if !h.enabled(c) {
		return
	}
	user, ok := avatarUser(c)
	if !ok {
		return
	}
	var r avatarCreateRequest
	if !bindAvatar(c, &r) {
		return
	}
	if !validTimestamp(r.CurrentTimestamp) {
		c.JSON(400, gin.H{"error": "Invalid playback timestamp"})
		return
	}
	ctx := c.Request.Context()
	var contextData any
	var learningID any
	switch r.Mode {
	case "tutor":
		if r.LearningSessionID <= 0 || !validateSegments(r.Segments) || r.Interview != nil {
			c.JSON(400, gin.H{"error": "Load an owned lesson with a nonempty transcript (max 200 KB of text) first"})
			return
		}
		var videoID, title string
		err := h.db.QueryRowContext(ctx, `SELECT video_id, video_title FROM learning_sessions WHERE id=$1 AND user_id=$2`, r.LearningSessionID, user).Scan(&videoID, &title)
		if err != nil {
			avatarError(c, err)
			return
		}
		learningID = r.LearningSessionID
		contextData = map[string]any{"video_id": videoID, "video_title": title, "segments": r.Segments, "target_language": "en"}
	case "interview":
		if !validPreferences(r.Interview) || r.LearningSessionID != 0 || len(r.Segments) != 0 {
			c.JSON(400, gin.H{"error": "Invalid interview preferences"})
			return
		}
		contextData = r.Interview
		r.CurrentTimestamp = nil
	default:
		c.JSON(400, gin.H{"error": "Mode must be tutor or interview"})
		return
	}
	raw, err := json.Marshal(contextData)
	if err != nil {
		avatarError(c, err)
		return
	}
	var random [16]byte
	if _, err = rand.Read(random[:]); err != nil {
		avatarError(c, err)
		return
	}
	id := hex.EncodeToString(random[:])
	duration := h.livekit.SessionDuration
	if r.Mode == "interview" && r.Interview.DurationMinutes > 0 {
		requested := time.Duration(r.Interview.DurationMinutes) * time.Minute
		if requested < duration {
			duration = requested
		}
	}
	expires := time.Now().UTC().Add(duration)
	token, err := h.livekit.JoinToken(id)
	if err != nil {
		avatarError(c, err)
		return
	}
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		avatarError(c, err)
		return
	}
	defer tx.Rollback()
	// Expired sessions cannot block new ones; remove the transient lesson payload.
	_, err = tx.ExecContext(ctx, `UPDATE avatar_sessions SET status=CASE WHEN report IS NOT NULL THEN 'completed' ELSE 'expired' END,ended_at=NOW(),context='{}'::jsonb WHERE status='active' AND expires_at<=NOW()`)
	if err != nil {
		avatarError(c, err)
		return
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO avatar_sessions(id,user_id,mode,learning_session_id,context,playback_seconds,expires_at) VALUES($1,$2,$3,$4,$5::jsonb,$6,$7)`, id, user, r.Mode, learningID, string(raw), r.CurrentTimestamp, expires)
	if err != nil {
		var pe *pq.Error
		if errors.As(err, &pe) && pe.Code == "23505" {
			c.JSON(409, gin.H{"error": "An avatar session is already active. End it before starting another."})
			return
		}
		avatarError(c, err)
		return
	}
	if err = tx.Commit(); err != nil {
		avatarError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusCreated, gin.H{"id": id, "room": services.AvatarRoom(id), "server_url": h.livekit.URL, "participant_token": token, "expires_at": expires})
}

type avatarStatus struct {
	ID        string          `json:"id"`
	Mode      string          `json:"mode"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	ExpiresAt time.Time       `json:"expires_at"`
	Report    json.RawMessage `json:"report,omitempty"`
}

const avatarStatusColumns = `id,mode,CASE WHEN status='active' AND expires_at<=NOW() THEN 'expired' ELSE status END,created_at,expires_at,COALESCE(report,'null'::jsonb)`

func (h *AvatarHandler) Get(c *gin.Context) {
	user, ok := avatarUser(c)
	if !ok {
		return
	}
	id, ok := avatarID(c)
	if !ok {
		return
	}
	var s avatarStatus
	err := h.db.QueryRowContext(c.Request.Context(), `SELECT `+avatarStatusColumns+` FROM avatar_sessions WHERE id=$1 AND user_id=$2`, id, user).Scan(&s.ID, &s.Mode, &s.Status, &s.CreatedAt, &s.ExpiresAt, &s.Report)
	if err != nil {
		avatarError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, s)
}
func (h *AvatarHandler) List(c *gin.Context) {
	user, ok := avatarUser(c)
	if !ok {
		return
	}
	rows, err := h.db.QueryContext(c.Request.Context(), `SELECT `+avatarStatusColumns+` FROM avatar_sessions WHERE user_id=$1 ORDER BY created_at DESC LIMIT 20`, user)
	if err != nil {
		avatarError(c, err)
		return
	}
	defer rows.Close()
	out := []avatarStatus{}
	for rows.Next() {
		var s avatarStatus
		if err = rows.Scan(&s.ID, &s.Mode, &s.Status, &s.CreatedAt, &s.ExpiresAt, &s.Report); err != nil {
			avatarError(c, err)
			return
		}
		out = append(out, s)
	}
	if err = rows.Err(); err != nil {
		avatarError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"sessions": out})
}
func (h *AvatarHandler) UpdateTimestamp(c *gin.Context) {
	user, ok := avatarUser(c)
	if !ok {
		return
	}
	id, ok := avatarID(c)
	if !ok {
		return
	}
	var r struct {
		CurrentTimestamp *float64 `json:"current_timestamp"`
	}
	if !bindAvatar(c, &r) {
		return
	}
	if !validTimestamp(r.CurrentTimestamp) {
		c.JSON(400, gin.H{"error": "Invalid playback timestamp"})
		return
	}
	result, err := h.db.ExecContext(c.Request.Context(), `UPDATE avatar_sessions SET playback_seconds=$1 WHERE id=$2 AND user_id=$3 AND mode='tutor' AND status='active' AND expires_at>NOW()`, r.CurrentTimestamp, id, user)
	if err != nil {
		avatarError(c, err)
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		avatarError(c, sql.ErrNoRows)
		return
	}
	c.Status(204)
}
func (h *AvatarHandler) End(c *gin.Context) {
	user, ok := avatarUser(c)
	if !ok {
		return
	}
	id, ok := avatarID(c)
	if !ok {
		return
	}
	// Idempotent, including retries after room-cleanup failure.
	var status string
	err := h.db.QueryRowContext(c.Request.Context(), `UPDATE avatar_sessions SET status=CASE WHEN status<>'active' THEN status WHEN report IS NOT NULL THEN 'completed' ELSE 'ended' END, ended_at=COALESCE(ended_at,NOW()),context='{}'::jsonb WHERE id=$1 AND user_id=$2 RETURNING status`, id, user).Scan(&status)
	if err != nil {
		avatarError(c, err)
		return
	}
	if h.livekit != nil {
		if err = h.livekit.DeleteRoom(c.Request.Context(), id); err != nil {
			slog.Warn("Avatar room cleanup failed", "error", err)
			c.JSON(502, gin.H{"error": "Session closed locally; room cleanup will be retried by the worker or on End again"})
			return
		}
	}
	c.JSON(200, gin.H{"status": status})
}

// Internal worker endpoints. They use a separate service secret, never a student JWT.
func (h *AvatarHandler) Claim(c *gin.Context) {
	id, ok := avatarID(c)
	if !ok {
		return
	}
	var mode string
	var raw json.RawMessage
	var ts sql.NullFloat64
	var expires time.Time
	err := h.db.QueryRowContext(c.Request.Context(), `UPDATE avatar_sessions SET claimed_at=NOW() WHERE id=$1 AND status='active' AND expires_at>NOW() AND claimed_at IS NULL RETURNING mode,context,playback_seconds,expires_at`, id).Scan(&mode, &raw, &ts, &expires)
	if err != nil {
		avatarError(c, err)
		return
	}
	var timestamp any
	if ts.Valid {
		timestamp = ts.Float64
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"id": id, "mode": mode, "context": raw, "current_timestamp": timestamp, "expires_at": expires, "identity": services.AvatarIdentity(id)})
}
func (h *AvatarHandler) WorkerStatus(c *gin.Context) {
	id, ok := avatarID(c)
	if !ok {
		return
	}
	var status string
	var ts sql.NullFloat64
	err := h.db.QueryRowContext(c.Request.Context(), `SELECT CASE WHEN status='active' AND expires_at<=NOW() THEN 'expired' ELSE status END,playback_seconds FROM avatar_sessions WHERE id=$1 AND claimed_at IS NOT NULL`, id).Scan(&status, &ts)
	if err != nil {
		avatarError(c, err)
		return
	}
	var timestamp any
	if ts.Valid {
		timestamp = ts.Float64
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"status": status, "current_timestamp": timestamp})
}
func (h *AvatarHandler) SaveReport(c *gin.Context) {
	id, ok := avatarID(c)
	if !ok {
		return
	}
	var r struct {
		Role              string   `json:"role"`
		Status            string   `json:"status"`
		AnsweredQuestions int      `json:"answered_questions"`
		OverallScore      *float64 `json:"overall_score"`
		Feedback          []string `json:"feedback"`
	}
	if !bindAvatar(c, &r) {
		return
	}
	if r.Status != "completed" || r.AnsweredQuestions < 0 || r.AnsweredQuestions > 30 || len(r.Feedback) != r.AnsweredQuestions || len(r.Role) > 100 || (r.OverallScore != nil && (*r.OverallScore < 0 || *r.OverallScore > 100)) {
		c.JSON(400, gin.H{"error": "Invalid report"})
		return
	}
	raw, err := json.Marshal(r)
	if err != nil || len(raw) > 65536 {
		c.JSON(400, gin.H{"error": "Invalid report"})
		return
	}
	result, err := h.db.ExecContext(c.Request.Context(), `UPDATE avatar_sessions SET report=$1::jsonb WHERE id=$2 AND mode='interview' AND status='active' AND claimed_at IS NOT NULL AND report IS NULL AND expires_at>NOW()`, string(raw), id)
	if err != nil {
		avatarError(c, err)
		return
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		avatarError(c, sql.ErrNoRows)
		return
	}
	c.Status(204)
}
func (h *AvatarHandler) WorkerEnd(c *gin.Context) {
	id, ok := avatarID(c)
	if !ok {
		return
	}
	// Preserve the report and never overwrite another terminal status.
	_, err := h.db.ExecContext(c.Request.Context(), `UPDATE avatar_sessions SET status=CASE WHEN report IS NOT NULL THEN 'completed' WHEN expires_at<=NOW() THEN 'expired' ELSE 'ended' END,ended_at=NOW(),context='{}'::jsonb WHERE id=$1 AND status='active' AND claimed_at IS NOT NULL`, id)
	if err != nil {
		avatarError(c, err)
		return
	}
	c.Status(204)
}

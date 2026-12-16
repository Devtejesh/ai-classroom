package handlers

import (
	"ai-classroom/backend/banking"
	"ai-classroom/backend/services"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"sort"
	"strings"
	"time"
)

type bankGroupMember struct {
	User    int64  `json:"user_id"`
	Name    string `json:"name"`
	Ready   bool   `json:"ready"`
	Attempt int64  `json:"attempt_id,omitempty"`
}
type bankGroupChat struct {
	Name string    `json:"name"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}
type bankGroupState struct {
	Host     int64             `json:"host"`
	Mode     string            `json:"mode"`
	Paper    banking.Paper     `json:"paper"`
	Members  []bankGroupMember `json:"members"`
	Chat     []bankGroupChat   `json:"chat"`
	Index    int               `json:"index"`
	Deadline *time.Time        `json:"deadline"`
	Created  time.Time         `json:"created"`
}

func (s *bankGroupState) member(u int64) int {
	for i, m := range s.Members {
		if m.User == u {
			return i
		}
	}
	return -1
}
func (s *bankGroupState) phase(now time.Time) string {
	if s.Deadline == nil {
		if now.After(s.Created.Add(2 * time.Hour)) {
			return "closed"
		}
		return "lobby"
	}
	if !now.Before(*s.Deadline) {
		return "closed"
	}
	return "running"
}
func groupName(tx *sql.Tx, c *gin.Context, u int64) string {
	var name string
	if tx.QueryRowContext(c.Request.Context(), `SELECT name FROM users WHERE id=$1`, u).Scan(&name) != nil || strings.TrimSpace(name) == "" {
		return "Participant"
	}
	r := []rune(strings.TrimSpace(name))
	if len(r) > 80 {
		r = r[:80]
	}
	return string(r)
}
func groupTouch(tx *sql.Tx, c *gin.Context, code string, u int64) error {
	_, e := tx.ExecContext(c.Request.Context(), `INSERT INTO banking_group_presence(code,user_id,last_seen) VALUES($1,$2,NOW()) ON CONFLICT(code,user_id) DO UPDATE SET last_seen=EXCLUDED.last_seen WHERE banking_group_presence.last_seen<NOW()-INTERVAL '8 seconds'`, code, u)
	return e
}
func groupHostAway(tx *sql.Tx, c *gin.Context, code string, host int64) (bool, error) {
	var away bool
	e := tx.QueryRowContext(c.Request.Context(), `SELECT NOT EXISTS (SELECT 1 FROM banking_group_presence WHERE code=$1 AND user_id=$2 AND last_seen>NOW()-INTERVAL '35 seconds')`, code, host).Scan(&away)
	return away, e
}
func groupSave(tx *sql.Tx, c *gin.Context, code string, s bankGroupState) error {
	raw, e := json.Marshal(s)
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(c.Request.Context(), `UPDATE banking_group_rooms SET state=$2::jsonb WHERE code=$1`, code, string(raw))
	return e
}
func groupView(tx *sql.Tx, c *gin.Context, code string, s bankGroupState, u int64) (gin.H, error) {
	phase := s.phase(time.Now())
	hostAway, e := groupHostAway(tx, c, code, s.Host)
	if e != nil {
		return nil, e
	}
	members := []gin.H{}
	results := []gin.H{}
	var own any

	for seat, m := range s.Members {
		entry := gin.H{"seat": seat + 1, "name": m.Name, "host": m.User == s.Host, "you": m.User == u, "ready": m.Ready}
		if m.Attempt > 0 && (m.User == u || phase == "closed") {
			var raw []byte
			var a banking.Attempt
			if e := tx.QueryRowContext(c.Request.Context(), `SELECT state FROM banking_attempts WHERE id=$1 AND user_id=$2 FOR SHARE`, m.Attempt, m.User).Scan(&raw); e != nil {
				return nil, e
			}
			if e := json.Unmarshal(raw, &a); e != nil {
				return nil, e
			}
			if phase == "closed" {
				a.Submitted = true
				r := a.Result()
				results = append(results, gin.H{"name": m.Name, "you": m.User == u, "score": r.Score, "correct": r.Correct, "wrong": r.Wrong, "skipped": r.Skipped, "ungraded": r.Ungraded})

			}
			if m.User == u {
				public := a.Public()
				if c.Query("compact") == "1" {
					delete(public, "questions")
					delete(public, "images")
				}
				own = gin.H{"id": m.Attempt, "attempt": public}
			}
		}
		members = append(members, entry)
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i]["score"].(float64) > results[j]["score"].(float64) })
	return gin.H{"code": code, "mode": s.Mode, "phase": phase, "host": s.Host == u, "host_away": hostAway, "title": s.Paper.Title, "exam": s.Paper.Exam, "stage": s.Paper.Stage, "count": len(s.Paper.Questions), "duration": s.Paper.Duration, "deadline": s.Deadline, "index": s.Index, "members": members, "chat": s.Chat, "own": own, "leaderboard": results}, nil
}
func registerBankingGroups(g *gin.RouterGroup, db *sql.DB, catalogue []banking.Paper) {
	media := newWatchMedia()
	registerBankGroupMedia(g, db, media)
	fail := func(c *gin.Context) { c.JSON(503, gin.H{"error": "Group room storage unavailable"}) }
	g.POST("/groups", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req struct {
			Paper  string `json:"paper_id"`
			Mode   string `json:"mode"`
			Rights bool   `json:"rights_confirmed"`
		}
		if c.ShouldBindJSON(&req) != nil || !req.Rights || (req.Mode != "study" && req.Mode != "competitive") {
			c.JSON(400, gin.H{"error": "Choose a paper, mode and confirm sharing rights"})
			return
		}
		u := c.GetInt64("user_id")
		ctx := c.Request.Context()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			fail(c)
			return
		}
		defer tx.Rollback()
		if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('banking-group'),hashtext($1))`, fmt.Sprint(u)); e != nil {
			fail(c)
			return
		}
		var count int
		if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM banking_group_rooms WHERE owner_id=$1 AND created_at>NOW()-INTERVAL '24 hours'`, u).Scan(&count); e != nil {
			fail(c)
			return
		}
		if count >= 20 {
			c.JSON(429, gin.H{"error": "Daily room limit reached"})
			return
		}
		var p banking.Paper
		for _, x := range catalogue {
			if x.ID == req.Paper {
				p = x
				break
			}
		}
		if strings.HasPrefix(req.Paper, "private-") {
			var raw []byte
			e = tx.QueryRowContext(ctx, `SELECT paper FROM banking_private_papers WHERE user_id=$1 AND paper_id=$2`, u, req.Paper).Scan(&raw)
			if e != nil || json.Unmarshal(raw, &p) != nil {
				c.JSON(404, gin.H{"error": "Owned paper not found"})
				return
			}
		}
		if p.ID == "" || len(p.Questions) == 0 || p.Duration < 1 || p.Duration > 21600 {
			c.JSON(400, gin.H{"error": "Paper unavailable"})
			return
		}
		code, e := scheduleSecret()
		if e != nil {
			fail(c)
			return
		}
		if p.Title == "" {
			p.Title = p.Exam + " · " + p.Stage + " · " + p.Level
		}
		name := groupName(tx, c, u)
		s := bankGroupState{Host: u, Mode: req.Mode, Paper: p, Members: []bankGroupMember{{User: u, Name: name, Ready: true}}, Chat: []bankGroupChat{}, Created: time.Now().UTC()}
		raw, e := json.Marshal(s)
		if e != nil {
			fail(c)
			return
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO banking_group_rooms(code,owner_id,state) VALUES($1,$2,$3::jsonb)`, code, u, string(raw)); e != nil {
			fail(c)
			return
		}
		if e = groupTouch(tx, c, code, u); e != nil {
			fail(c)
			return
		}
		view, e := groupView(tx, c, code, s, u)
		if e != nil || tx.Commit() != nil {
			fail(c)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(201, view)
	})
	handle := func(action string) gin.HandlerFunc {
		return func(c *gin.Context) {
			u := c.GetInt64("user_id")
			code := strings.ToLower(strings.TrimSpace(c.Param("code")))
			if len(code) != 32 {
				c.JSON(404, gin.H{"error": "Invalid room code"})
				return
			}
			ctx := c.Request.Context()
			tx, e := db.BeginTx(ctx, nil)
			if e != nil {
				fail(c)
				return
			}
			defer tx.Rollback()
			var raw []byte
			query := `SELECT state FROM banking_group_rooms WHERE code=$1 FOR UPDATE`
			if action == "get" {
				query = `SELECT state FROM banking_group_rooms WHERE code=$1 FOR SHARE`
			}
			e = tx.QueryRowContext(ctx, query, code).Scan(&raw)
			if e == sql.ErrNoRows {
				c.JSON(404, gin.H{"error": "Room not found"})
				return
			}
			var s bankGroupState
			if e != nil || json.Unmarshal(raw, &s) != nil {
				fail(c)
				return
			}
			i := s.member(u)
			now := time.Now().UTC()
			phase := s.phase(now)
			changed := false
			if action == "join" && i < 0 {
				if phase != "lobby" || len(s.Members) >= 10 {
					c.JSON(409, gin.H{"error": "Room full or already started"})
					return
				}
				s.Members = append(s.Members, bankGroupMember{User: u, Name: groupName(tx, c, u)})
				i = len(s.Members) - 1
				changed = true
			}
			if i < 0 {
				c.JSON(403, gin.H{"error": "Join the room first"})
				return
			}
			if e = groupTouch(tx, c, code, u); e != nil {
				fail(c)
				return
			}
			switch action {
			case "ready":
				if phase != "lobby" {
					c.JSON(409, gin.H{"error": "Room already started"})
					return
				}
				s.Members[i].Ready = !s.Members[i].Ready
				changed = true
			case "start":
				if s.Host != u || phase != "lobby" {
					c.JSON(403, gin.H{"error": "Only the host may start a waiting room"})
					return
				}
				if len(s.Members) < 2 {
					c.JSON(409, gin.H{"error": "Invite at least one friend"})
					return
				}
				for _, m := range s.Members {
					if !m.Ready {
						c.JSON(409, gin.H{"error": "All participants must be ready"})
						return
					}
				}
				deadline := now.Add(time.Duration(s.Paper.Duration) * time.Second)
				s.Deadline = &deadline
				p := s.Paper
				p.ID = "group-" + code
				p.Kind = "group"
				p.CloseAt = &deadline
				for j, m := range s.Members {
					a := banking.Attempt{Paper: p, Answers: map[string]int{}, Deadline: deadline}
					b, err := json.Marshal(a)
					if err != nil {
						fail(c)
						return
					}
					if e = tx.QueryRowContext(ctx, `INSERT INTO banking_attempts(user_id,state) VALUES($1,$2::jsonb) RETURNING id`, m.User, string(b)).Scan(&s.Members[j].Attempt); e != nil {
						fail(c)
						return
					}
				}
				changed = true
			case "finish":
				if s.Host != u || s.Mode != "study" || phase != "running" {
					c.JSON(403, gin.H{"error": "Only study host may end the study room"})
					return
				}
				s.Deadline = &now
				for _, m := range s.Members {
					var b []byte
					var a banking.Attempt
					if e = tx.QueryRowContext(ctx, `SELECT state FROM banking_attempts WHERE id=$1 AND user_id=$2 FOR UPDATE`, m.Attempt, m.User).Scan(&b); e != nil || json.Unmarshal(b, &a) != nil {
						fail(c)
						return
					}
					a.Deadline = now
					a.Paper.CloseAt = &now
					a.Submitted = true
					b, e = json.Marshal(a)
					if e != nil {
						fail(c)
						return
					}
					if _, e = tx.ExecContext(ctx, `UPDATE banking_attempts SET state=$1::jsonb WHERE id=$2 AND user_id=$3`, string(b), m.Attempt, m.User); e != nil {
						fail(c)
						return
					}
				}
				changed = true
			case "navigate":
				away, e := groupHostAway(tx, c, code, s.Host)
				if e != nil {
					fail(c)
					return
				}
				if (s.Host != u && !away) || s.Mode != "study" || phase != "running" {
					c.JSON(403, gin.H{"error": "Only the study host may navigate while connected"})
					return
				}
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
				var r struct {
					Index int `json:"index"`
				}
				if c.ShouldBindJSON(&r) != nil || r.Index < 0 || r.Index >= len(s.Paper.Questions) {
					c.JSON(400, gin.H{"error": "Invalid question"})
					return
				}
				s.Index = r.Index
				changed = true
			case "chat":
				if s.Mode != "study" || phase == "closed" {
					c.JSON(403, gin.H{"error": "Chat unavailable"})
					return
				}
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
				var r struct {
					Text string `json:"text"`
				}
				if c.ShouldBindJSON(&r) != nil || strings.TrimSpace(r.Text) == "" || len([]rune(r.Text)) > 500 {
					c.JSON(400, gin.H{"error": "Message must contain 1–500 characters"})
					return
				}
				s.Chat = append(s.Chat, bankGroupChat{Name: s.Members[i].Name, Text: strings.TrimSpace(r.Text), At: now})
				if len(s.Chat) > 100 {
					s.Chat = s.Chat[len(s.Chat)-100:]
				}
				changed = true
			}
			if changed {
				if e = groupSave(tx, c, code, s); e != nil {
					fail(c)
					return
				}
			}
			view, e := groupView(tx, c, code, s, u)
			if e != nil || tx.Commit() != nil {
				fail(c)
				return
			}
			c.Header("Cache-Control", "no-store")
			c.JSON(200, view)
		}
	}
	g.POST("/groups/:code/tutor", func(c *gin.Context) {
		var raw []byte
		var s bankGroupState
		code := c.Param("code")
		e := db.QueryRowContext(c.Request.Context(), `SELECT state FROM banking_group_rooms WHERE code=$1`, code).Scan(&raw)
		if e != nil || json.Unmarshal(raw, &s) != nil {
			c.JSON(404, gin.H{"error": "Room unavailable"})
			return
		}
		if s.Host != c.GetInt64("user_id") || s.Mode != "study" || s.phase(time.Now()) != "running" || s.Index < 0 || s.Index >= len(s.Paper.Questions) {
			c.JSON(403, gin.H{"error": "Only the active study host may ask the tutor"})
			return
		}
		p := s.Paper
		p.ID = "group-" + code
		p.Questions = []banking.Question{p.Questions[s.Index]}
		bankingExplain(c, db, banking.Attempt{Paper: p})
	})
	g.GET("/groups/:code", handle("get"))
	for _, action := range []string{"join", "ready", "start", "navigate", "chat", "finish"} {
		g.POST("/groups/:code/"+action, handle(action))
	}
}

// Study media is separate from avatar dispatch; reuse Watch Party's configured LiveKit project.
func registerBankGroupMedia(g *gin.RouterGroup, db *sql.DB, media *watchMedia) {
	g.GET("/group-media/limits", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"enabled": media.enabled, "max_members": media.max})
	})
	g.POST("/groups/:code/media-token", func(c *gin.Context) {
		if !media.enabled {
			c.JSON(503, gin.H{"error": "Group audio/video not configured"})
			return
		}
		code := strings.ToLower(strings.TrimSpace(c.Param("code")))
		uid := c.GetInt64("user_id")
		ctx := c.Request.Context()
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			c.JSON(503, gin.H{"error": "Room unavailable"})
			return
		}
		defer tx.Rollback()
		var b []byte
		var s bankGroupState
		if e = tx.QueryRowContext(ctx, `SELECT state FROM banking_group_rooms WHERE code=$1 FOR UPDATE`, code).Scan(&b); e != nil || json.Unmarshal(b, &s) != nil {
			c.JSON(404, gin.H{"error": "Room unavailable"})
			return
		}
		seat := s.member(uid)
		if seat < 0 || s.Mode != "study" || s.phase(time.Now()) != "running" || len(s.Members) > media.max || time.Until(*s.Deadline) < 30*time.Second {
			c.JSON(403, gin.H{"error": "Study call unavailable or room capacity exceeded"})
			return
		}
		// Keep a durable cleanup flag; the timer survives process restarts.
		if _, e = tx.ExecContext(ctx, `UPDATE banking_group_rooms SET media_requested=true WHERE code=$1`, code); e != nil {
			c.JSON(503, gin.H{"error": "Room unavailable"})
			return
		}
		key := "bank-" + code
		if e = media.rpc(ctx, "CreateRoom", key, map[string]any{"name": "wp-" + key, "max_participants": len(s.Members), "empty_timeout": 30, "departure_timeout": 15, "agents": []any{}}); e != nil {
			c.JSON(503, gin.H{"error": "Could not open study call"})
			return
		}
		ttl := 90 * time.Second
		if left := time.Until(*s.Deadline); left < ttl {
			ttl = left
		}
		if ttl <= 0 {
			c.JSON(409, gin.H{"error": "Study ended"})
			return
		}
		token, e := services.SignWatchMediaToken(media.key, media.secret, fmt.Sprintf("seat-%d", seat+1), s.Members[seat].Name, map[string]any{"room": "wp-" + key, "roomJoin": true, "canPublish": true, "canSubscribe": true, "canPublishData": false, "canUpdateOwnMetadata": false, "canPublishSources": []string{"camera", "microphone"}}, time.Now(), ttl)
		if e != nil {
			c.JSON(503, gin.H{"error": "Call token unavailable"})
			return
		}
		if tx.Commit() != nil {
			c.JSON(503, gin.H{"error": "Call reservation unavailable"})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"url": media.ws, "token": token})
	})
	if media.enabled {
		go func() {
			ticker := time.NewTicker(20 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				func() {
					ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()
					rows, e := db.QueryContext(ctx, `SELECT code FROM banking_group_rooms WHERE media_requested AND (state->>'deadline')::timestamptz<=NOW() LIMIT 20`)
					if e != nil {
						return
					}
					codes := []string{}
					for rows.Next() {
						var code string
						if rows.Scan(&code) == nil {
							codes = append(codes, code)
						}
					}
					rows.Close()
					for _, code := range codes {
						if media.rpc(ctx, "DeleteRoom", "bank-"+code, map[string]any{"room": "wp-bank-" + code}) == nil {
							_, _ = db.ExecContext(ctx, `UPDATE banking_group_rooms SET media_requested=false WHERE code=$1`, code)
						}
					}
				}()
			}
		}()
	}
}

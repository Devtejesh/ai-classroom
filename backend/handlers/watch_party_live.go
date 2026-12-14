package handlers

import (
	"ai-classroom/backend/monitoring"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"ai-classroom/backend/services"
	"github.com/gin-gonic/gin"
)

type watchMedia struct {
	ws, base, key, secret string
	max                   int
	enabled               bool
	client                *http.Client
	mu                    sync.Mutex
	issued                map[string]map[int]bool
}

func newWatchMedia() *watchMedia {
	// Explicit opt-in; a dedicated LiveKit project is recommended so calls never dispatch avatar agents.
	m := &watchMedia{max: 8, issued: map[string]map[int]bool{}, client: &http.Client{
		Transport: monitoring.TracedTransport("WatchParty.Media"), Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if n, e := strconv.Atoi(os.Getenv("WATCH_PARTY_MEDIA_MAX")); e == nil && n >= 2 && n <= 20 {
		m.max = n
	}
	if os.Getenv("WATCH_PARTY_MEDIA_ENABLED") != "true" {
		return m
	}
	m.key = strings.TrimSpace(os.Getenv("WATCH_PARTY_LIVEKIT_API_KEY"))
	m.secret = os.Getenv("WATCH_PARTY_LIVEKIT_API_SECRET")
	raw := strings.TrimSpace(os.Getenv("WATCH_PARTY_LIVEKIT_URL"))
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || len(m.secret) < 16 || m.key == "" {
		return m
	}
	switch u.Scheme {
	case "wss", "https":
		u.Scheme = "wss"
	case "ws", "http":
		if u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" {
			return m
		}
		u.Scheme = "ws"
	default:
		return m
	}
	m.ws = strings.TrimRight(u.String(), "/")
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else {
		u.Scheme = "http"
	}
	m.base = strings.TrimRight(u.String(), "/")
	m.enabled = true
	return m
}
func (m *watchMedia) rpc(ctx context.Context, method, code string, body map[string]any) error {
	if !m.enabled {
		return errors.New("live calls are not configured")
	}
	room := "wp-" + code
	grants := map[string]any{"roomAdmin": true, "room": room}
	if method == "DeleteRoom" || method == "CreateRoom" {
		grants = map[string]any{"roomCreate": true}
	}
	token, e := services.SignWatchMediaToken(m.key, m.secret, "", "", grants, time.Now(), time.Minute)
	if e != nil {
		return e
	}
	b, e := json.Marshal(body)
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, m.base+"/twirp/livekit.RoomService/"+method, bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, e := m.client.Do(req)
	if e != nil {
		return errors.New("media service unavailable")
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		return nil
	}
	if res.StatusCode == 404 && (method == "DeleteRoom" || method == "RemoveParticipant") {
		return nil
	}
	return fmt.Errorf("media service HTTP %d", res.StatusCode)
}
func (m *watchMedia) mark(code string, seat int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.issued[code] == nil {
		if len(m.issued) >= 30 {
			return false
		}
		m.issued[code] = map[int]bool{}
	}
	if len(m.issued[code]) >= 200 && !m.issued[code][seat] {
		return false
	}
	m.issued[code][seat] = true
	return true
}
func (m *watchMedia) forget(code string, seat int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if seat == 0 {
		delete(m.issued, code)
	} else {
		delete(m.issued[code], seat)
	}
}
func (m *watchMedia) remove(ctx context.Context, code string, seat int) error {
	m.mu.Lock()
	tracked := m.issued[code] != nil && (seat == 0 || m.issued[code][seat])
	m.mu.Unlock()
	if !tracked {
		return nil
	}
	method := "RemoveParticipant"
	body := map[string]any{"room": "wp-" + code, "identity": fmt.Sprintf("seat-%d", seat)}
	if seat == 0 {
		method = "DeleteRoom"
		body = map[string]any{"room": "wp-" + code}
	}
	if e := m.rpc(ctx, method, code, body); e != nil {
		return e
	}
	m.forget(code, seat)
	return nil
}
func (m *watchMedia) cleanup(svc *services.WatchPartyService) {
	if !m.enabled {
		return
	}
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			active := svc.ActiveMediaRooms()
			m.mu.Lock()
			copyMap := map[string][]int{}
			for code, seats := range m.issued {
				if active[code] == nil {
					copyMap[code] = []int{0}
					continue
				}
				for seat := range seats {
					if !active[code][seat] {
						copyMap[code] = append(copyMap[code], seat)
					}
				}
			}
			m.mu.Unlock()
			for code, seats := range copyMap {
				for _, seat := range seats {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					if e := m.remove(ctx, code, seat); e != nil {
						log.Print("Watch Party media cleanup will retry")
					}
					cancel()
				}
			}
		}
	}()
}
func watchPartyName(c *gin.Context, db *sql.DB, uid string) string {
	var name string
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if db.QueryRowContext(ctx, `SELECT name FROM users WHERE id = $1`, uid).Scan(&name) != nil {
		return "Participant"
	}
	return name
}
func registerWatchLiveRoutes(group *gin.RouterGroup, svc *services.WatchPartyService, media *watchMedia) {
	group.GET("/media/limits", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"enabled": media.enabled, "max_members": media.max})
	})
	group.POST("/rooms/:code/media-token", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		if !media.enabled {
			c.JSON(503, gin.H{"error": "Live calls are not enabled. Synchronized playback and chat still work."})
			return
		}
		code := c.Param("code")
		r, e := svc.MediaAccess(uid, code, media.max)
		if e != nil {
			watchPartyReply(c, nil, e, 400)
			return
		}
		if e = svc.AllowMediaToken(uid, code); e != nil {
			watchPartyReply(c, nil, e, 400)
			return
		}
		name := "Participant"
		for _, p := range r.Members {
			if p.Seat == r.You {
				name = p.Name
			}
		}
		// Explicit room creation bounds media participants. No agent or recording requested.
		if !media.mark(code, r.You) {
			c.JSON(429, gin.H{"error": "Live media capacity reached"})
			return
		}
		if e = media.rpc(c.Request.Context(), "CreateRoom", code, map[string]any{"name": "wp-" + code, "max_participants": r.Capacity, "empty_timeout": 60, "departure_timeout": 15, "agents": []any{}}); e != nil {
			c.JSON(503, gin.H{"error": "Could not open media room. Try again shortly."})
			return
		}
		if _, e = svc.MediaAccess(uid, code, media.max); e != nil {
			watchPartyReply(c, nil, e, 400)
			return
		}
		token, e := services.SignWatchMediaToken(media.key, media.secret, fmt.Sprintf("seat-%d", r.You), name, map[string]any{"room": "wp-" + code, "roomJoin": true, "canPublish": true, "canSubscribe": true, "canPublishData": false, "canUpdateOwnMetadata": false, "canPublishSources": []string{"camera", "microphone", "screen_share", "screen_share_audio"}}, time.Now(), 90*time.Second)
		if e != nil {
			c.JSON(503, gin.H{"error": "Media token unavailable"})
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"url": media.ws, "token": token})
	})
	group.POST("/rooms/:code/remove", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		var b struct {
			Seat int `json:"seat"`
		}
		if !watchPartyBody(c, &b) {
			return
		}
		code := c.Param("code")
		r, e := svc.RemoveGuest(uid, code, b.Seat)
		if e != nil {
			watchPartyReply(c, nil, e, 400)
			return
		}
		if e = media.remove(c.Request.Context(), code, b.Seat); e != nil {
			log.Print("Watch Party guest media removal queued for cleanup")
		}
		watchPartyReply(c, r, nil, 200)
	})
	group.POST("/rooms/:code/mute", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		var b struct {
			Seat     int    `json:"seat"`
			TrackSID string `json:"track_sid"`
		}
		if !watchPartyBody(c, &b) {
			return
		}
		code := c.Param("code")
		r, e := svc.MediaAccess(uid, code, media.max)
		if e != nil || !r.IsHost || b.Seat <= 1 || !strings.HasPrefix(b.TrackSID, "TR_") || len(b.TrackSID) > 100 {
			c.JSON(403, gin.H{"error": "Host permission required"})
			return
		}
		found := false
		for _, p := range r.Members {
			if p.Seat == b.Seat {
				found = true
			}
		}
		if !found {
			c.JSON(404, gin.H{"error": "Participant unavailable"})
			return
		}
		if e = media.rpc(c.Request.Context(), "MutePublishedTrack", code, map[string]any{"room": "wp-" + code, "identity": fmt.Sprintf("seat-%d", b.Seat), "track_sid": b.TrackSID, "muted": true}); e != nil {
			c.JSON(503, gin.H{"error": "Could not mute participant"})
			return
		}
		c.JSON(200, gin.H{"muted": true})
	})
}

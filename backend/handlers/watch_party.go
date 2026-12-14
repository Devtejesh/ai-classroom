package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"ai-classroom/backend/services"
	"github.com/gin-gonic/gin"
)

// All routes must be registered inside the existing JWT-authenticated group.
func RegisterWatchPartyRoutes(group *gin.RouterGroup, db *sql.DB) {
	max, _ := strconv.Atoi(os.Getenv("WATCH_PARTY_MAX_MEMBERS"))
	svc := services.NewWatchPartyService(max)
	media := newWatchMedia()
	registerWatchLiveRoutes(group, svc, media)
	media.cleanup(svc)
	group.GET("/limits", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.JSON(200, gin.H{"max_members": svc.MaxMembers()})
	})
	group.POST("/rooms", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		var body struct {
			VideoID  string `json:"video_id"`
			Capacity int    `json:"capacity"`
		}
		if !watchPartyBody(c, &body) {
			return
		}
		out, err := svc.Create(uid, body.VideoID, body.Capacity)
		if err == nil { out, err = svc.SetDisplayName(uid, out.Code, watchPartyName(c, db, uid)) }
		watchPartyReply(c, out, err, 201)
	})
	group.POST("/rooms/:code/join", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		out, err := svc.Join(uid, c.Param("code"))
		if err == nil { out, err = svc.SetDisplayName(uid, out.Code, watchPartyName(c, db, uid)) }
		watchPartyReply(c, out, err, 200)
	})
	group.GET("/rooms/:code", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		after, err := strconv.ParseUint(c.DefaultQuery("after", "0"), 10, 64)
		if err != nil {
			watchPartyReply(c, nil, services.ErrWatchInvalid, 400)
			return
		}
		out, err := svc.Watch(c.Request.Context(), uid, c.Param("code"), after, c.Query("wait") == "1")
		if c.Request.Context().Err() != nil {
			return
		}
		watchPartyReply(c, out, err, 200)
	})
	group.POST("/rooms/:code/control", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		var body struct {
			Action   string   `json:"action"`
			Position *float64 `json:"position"`
		}
		if !watchPartyBody(c, &body) {
			return
		}
		if body.Position == nil {
			watchPartyReply(c, nil, services.ErrWatchInvalid, 400)
			return
		}
		out, err := svc.Control(uid, c.Param("code"), body.Action, *body.Position)
		watchPartyReply(c, out, err, 200)
	})
	group.POST("/rooms/:code/chat", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		var body struct {
			Text string `json:"text"`
		}
		if !watchPartyBody(c, &body) {
			return
		}
		out, err := svc.Chat(uid, c.Param("code"), body.Text)
		watchPartyReply(c, out, err, 200)
	})
	group.DELETE("/rooms/:code", func(c *gin.Context) {
		uid, ok := watchPartyUser(c)
		if !ok {
			return
		}
		code := c.Param("code")
		before, _ := svc.Watch(c.Request.Context(), uid, code, 0, false)
		err := svc.Leave(uid, code)
		if err == nil { seat := before.You; if before.IsHost { seat = 0 }; if seat > 0 || before.IsHost { _ = media.remove(c.Request.Context(), code, seat) } }
		watchPartyReply(c, gin.H{"left": true}, err, 200)
	})
}
func watchPartyUser(c *gin.Context) (string, bool) {
	v, ok := c.Get("user_id")
	if !ok || v == nil {
		c.JSON(401, gin.H{"error": "authentication required"})
		return "", false
	}
	return fmt.Sprint(v), true
}
func watchPartyBody(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		c.JSON(400, gin.H{"error": "invalid JSON body"})
		return false
	}
	return true
}
func watchPartyReply(c *gin.Context, out any, err error, status int) {
	c.Header("Cache-Control", "no-store")
	if err == nil {
		c.JSON(status, out)
		return
	}
	message := err.Error()
	switch {
	case errors.Is(err, services.ErrWatchInvalid):
		status = 400
	case errors.Is(err, services.ErrWatchMissing):
		status = 404
	case errors.Is(err, services.ErrWatchForbidden):
		status = 403
	case errors.Is(err, services.ErrWatchFull), errors.Is(err, services.ErrWatchConflict):
		status = 409
	case errors.Is(err, services.ErrWatchBusy):
		status = 429
	default:
		status = 500
		message = "watch party request failed"
	}
	c.JSON(status, gin.H{"error": message})
}

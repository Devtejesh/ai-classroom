package services

import (
	"ai-classroom/backend/monitoring"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AvatarAgentName = "ai-classroom-interviewer"

type LiveKitService struct {
	URL             string
	apiURL          string
	key             string
	secret          string
	SessionDuration time.Duration
	client          *http.Client
}

func NewLiveKitServiceFromEnv() (*LiveKitService, error) {
	raw := strings.TrimSpace(os.Getenv("LIVEKIT_URL"))
	key, secret := os.Getenv("LIVEKIT_API_KEY"), os.Getenv("LIVEKIT_API_SECRET")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "wss" && u.Scheme != "ws") || key == "" || secret == "" {
		return nil, errors.New("LiveKit configuration missing or invalid")
	}
	// Plain ws is for loopback development only.
	if u.Scheme == "ws" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1" {
		return nil, errors.New("LiveKit requires wss outside localhost")
	}
	seconds := 300
	if value := os.Getenv("AVATAR_SESSION_SECONDS"); value != "" {
		seconds, err = strconv.Atoi(value)
		if err != nil || seconds < 60 || seconds > 900 {
			return nil, errors.New("AVATAR_SESSION_SECONDS must be 60-900")
		}
	}
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else {
		u.Scheme = "http"
	}
	return &LiveKitService{URL: raw, apiURL: strings.TrimRight(u.String(), "/"), key: key, secret: secret, SessionDuration: time.Duration(seconds) * time.Second, client: &http.Client{
		Transport: monitoring.TracedTransport("LiveKit.API"), Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func AvatarRoom(id string) string     { return "ac-" + id }
func AvatarIdentity(id string) string { return "student-" + id }

func (s *LiveKitService) sign(subject string, ttl time.Duration, grants jwt.MapClaims) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{"iss": s.key, "sub": subject, "iat": now.Unix(), "nbf": now.Add(-5 * time.Second).Unix(), "exp": now.Add(ttl).Unix()}
	for k, v := range grants {
		claims[k] = v
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.secret))
}

// The first participant creates the private room and dispatches the named agent.
// Job metadata carries only the random session ID, never a transcript or secret.
func (s *LiveKitService) JoinToken(id string) (string, error) {
	metadata, err := json.Marshal(map[string]string{"session_id": id})
	if err != nil {
		return "", err
	}
	return s.sign(AvatarIdentity(id), 90*time.Second, jwt.MapClaims{
		"video":      map[string]any{"roomJoin": true, "room": AvatarRoom(id), "canPublish": true, "canSubscribe": true, "canPublishData": true, "canPublishSources": []string{"microphone"}},
		"roomConfig": map[string]any{"emptyTimeout": 30, "departureTimeout": 10, "agents": []map[string]string{{"agentName": AvatarAgentName, "metadata": string(metadata)}}},
	})
}

// Server-only credentials. DeleteRoom forcibly disconnects the entire private room.
func (s *LiveKitService) DeleteRoom(ctx context.Context, id string) error {
	token, err := s.sign("avatar-room-cleanup", 30*time.Second, jwt.MapClaims{"video": map[string]any{"roomCreate": true}})
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"room": AvatarRoom(id)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.apiURL+"/twirp/livekit.RoomService/DeleteRoom", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	var rpc struct {
		Code string `json:"code"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&rpc)
	if rpc.Code == "not_found" {
		return nil
	}
	return fmt.Errorf("LiveKit room cleanup returned HTTP %d", resp.StatusCode)
}

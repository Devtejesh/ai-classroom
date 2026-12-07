package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func parseTestToken(t *testing.T, value string) jwt.MapClaims {
	t.Helper()
	parsed, err := jwt.Parse(value, func(token *jwt.Token) (any, error) { return []byte("unit-test-secret"), nil }, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !parsed.Valid {
		t.Fatalf("invalid test token: %v", err)
	}
	return parsed.Claims.(jwt.MapClaims)
}
func configureTestService(t *testing.T, ws string) *LiveKitService {
	t.Helper()
	t.Setenv("LIVEKIT_URL", ws)
	t.Setenv("LIVEKIT_API_KEY", "unit-test-key")
	t.Setenv("LIVEKIT_API_SECRET", "unit-test-secret")
	t.Setenv("AVATAR_SESSION_SECONDS", "120")
	service, err := NewLiveKitServiceFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	return service
}
func TestJoinTokenScopesAndDispatch(t *testing.T) {
	service := configureTestService(t, "wss://test.livekit.example")
	id := "1234567890abcdef1234567890abcdef"
	token, err := service.JoinToken(id)
	if err != nil {
		t.Fatal(err)
	}
	claims := parseTestToken(t, token)
	if claims["iss"] != "unit-test-key" || claims["sub"] != AvatarIdentity(id) {
		t.Fatalf("wrong identity")
	}
	video := claims["video"].(map[string]any)
	if video["room"] != AvatarRoom(id) || video["roomJoin"] != true || video["canPublishData"] != true || video["roomCreate"] != nil || video["roomAdmin"] != nil {
		t.Fatal("unsafe participant grants")
	}
	sources := video["canPublishSources"].([]any)
	if len(sources) != 1 || sources[0] != "microphone" {
		t.Fatal("publishing not restricted to microphone")
	}
	config := claims["roomConfig"].(map[string]any)
	agent := config["agents"].([]any)[0].(map[string]any)
	var metadata map[string]string
	if err := json.Unmarshal([]byte(agent["metadata"].(string)), &metadata); err != nil {
		t.Fatal(err)
	}
	if agent["agentName"] != AvatarAgentName || metadata["session_id"] != id || len(metadata) != 1 {
		t.Fatal("incorrect agent dispatch")
	}
	expires, _ := claims.GetExpirationTime()
	if expires == nil || expires.Time.After(time.Now().Add(91*time.Second)) {
		t.Fatal("join token too long")
	}
}
func TestDeleteRoomUsesServerGrant(t *testing.T) {
	id := "1234567890abcdef1234567890abcdef"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/twirp/livekit.RoomService/DeleteRoom" {
			t.Error("wrong room cleanup endpoint")
		}
		claims := parseTestToken(t, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		video := claims["video"].(map[string]any)
		if video["roomCreate"] != true {
			t.Error("missing server cleanup grant")
		}
		var payload map[string]string
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload["room"] != AvatarRoom(id) {
			t.Error("wrong room")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	service := configureTestService(t, strings.Replace(server.URL, "http://", "ws://", 1))
	if err := service.DeleteRoom(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}
func TestRejectInsecureRemoteLiveKitURL(t *testing.T) {
	t.Setenv("LIVEKIT_URL", "ws://remote.example")
	t.Setenv("LIVEKIT_API_KEY", "key")
	t.Setenv("LIVEKIT_API_SECRET", "secret")
	if _, err := NewLiveKitServiceFromEnv(); err == nil {
		t.Fatal("insecure remote URL accepted")
	}
}

package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWatchPartyLivePermissions(t *testing.T) {
	s := NewWatchPartyService(50)
	r, e := s.Create("a", "abcdefghijk", 4)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.MediaAccess("other", r.Code, 8); !errors.Is(e, ErrWatchForbidden) {
		t.Fatal(e)
	}
	if _, e = s.MediaAccess("a", r.Code, 2); !errors.Is(e, ErrWatchFull) {
		t.Fatal(e)
	}
	b, e := s.Join("b", r.Code)
	if e != nil {
		t.Fatal(e)
	}
	r, e = s.SetDisplayName("b", r.Code, "  Friend B  ")
	if e != nil || r.Members[1].Name != "Friend B" {
		t.Fatal(r, e)
	}
	if _, e = s.RemoveGuest("b", r.Code, 1); !errors.Is(e, ErrWatchForbidden) {
		t.Fatal(e)
	}
	if _, e = s.RemoveGuest("a", r.Code, b.You); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Join("b", r.Code); !errors.Is(e, ErrWatchForbidden) {
		t.Fatal("blocked guest rejoined", e)
	}
	if _, e = s.Watch(context.Background(), "b", r.Code, 0, false); !errors.Is(e, ErrWatchForbidden) {
		t.Fatal(e)
	}
}
func TestWatchPartyMediaToken(t *testing.T) {
	now := time.Unix(10000, 0)
	secret := "12345678901234567890"
	tok, e := SignWatchMediaToken("key", secret, "seat-1", "Host", map[string]any{"roomJoin": true, "room": "wp-test", "canPublishData": false}, now, 90*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	p := strings.Split(tok, ".")
	if len(p) != 3 {
		t.Fatal(tok)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(p[0] + "." + p[1]))
	sig, _ := base64.RawURLEncoding.DecodeString(p[2])
	if !hmac.Equal(sig, mac.Sum(nil)) {
		t.Fatal("signature")
	}
	b, _ := base64.RawURLEncoding.DecodeString(p[1])
	var claims map[string]any
	if json.Unmarshal(b, &claims) != nil || claims["exp"] != float64(10090) || claims["sub"] != "seat-1" {
		t.Fatal(claims)
	}
	if _, e = SignWatchMediaToken("key", secret, "", "", nil, now, time.Hour); e == nil {
		t.Fatal("long TTL accepted")
	}
}

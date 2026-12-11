package services

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"
)

const partyTestVideo = "dQw4w9WgXcQ"

func partyCreate(t *testing.T, s *WatchPartyService, capacity int) WatchPartySnapshot {
	t.Helper()
	r, e := s.Create("host", partyTestVideo, capacity)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestWatchPartyCapacityAndPermissions(t *testing.T) {
	s := NewWatchPartyService(50)
	r := partyCreate(t, s, 2)
	if !r.IsHost || len(r.Members) != 1 || r.Capacity != 2 || r.Playing {
		t.Fatalf("bad create: %+v", r)
	}
	if _, e := s.Create("host", partyTestVideo, 3); !errors.Is(e, ErrWatchConflict) {
		t.Fatalf("duplicate create: %v", e)
	}
	if _, e := s.Watch(context.Background(), "outsider", r.Code, 0, false); !errors.Is(e, ErrWatchForbidden) {
		t.Fatalf("outsider: %v", e)
	}
	g, e := s.Join("guest", r.Code)
	if e != nil || g.IsHost || len(g.Members) != 2 {
		t.Fatalf("join: %+v %v", g, e)
	}
	g, e = s.Join("guest", r.Code)
	if e != nil || len(g.Members) != 2 {
		t.Fatalf("idempotent join: %v", e)
	}
	if _, e = s.Join("extra", r.Code); !errors.Is(e, ErrWatchFull) {
		t.Fatalf("capacity: %v", e)
	}
	if _, e = s.Control("guest", r.Code, "play", 0); !errors.Is(e, ErrWatchForbidden) {
		t.Fatalf("guest control: %v", e)
	}
	if e = s.Leave("guest", r.Code); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Join("extra", r.Code); e != nil {
		t.Fatal(e)
	}
	if e = s.Leave("host", r.Code); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Watch(context.Background(), "extra", r.Code, 0, false); !errors.Is(e, ErrWatchMissing) {
		t.Fatalf("host close: %v", e)
	}
}
func TestWatchPartyPlaybackAndChat(t *testing.T) {
	s := NewWatchPartyService(50)
	now := time.Now()
	s.now = func() time.Time { return now }
	r := partyCreate(t, s, 5)
	if _, e := s.Control("host", r.Code, "play", math.NaN()); !errors.Is(e, ErrWatchInvalid) {
		t.Fatal(e)
	}
	play, e := s.Control("host", r.Code, "play", 12)
	if e != nil || !play.Playing {
		t.Fatal(e)
	}
	now = now.Add(5 * time.Second)
	at, e := s.Watch(context.Background(), "host", r.Code, 0, false)
	if e != nil || at.Position != 17 {
		t.Fatalf("position %v %v", at.Position, e)
	}
	pause, e := s.Control("host", r.Code, "pause", 17)
	if e != nil || pause.Playing {
		t.Fatal(e)
	}
	now = now.Add(3 * time.Second)
	at, e = s.Watch(context.Background(), "host", r.Code, 0, false)
	if e != nil || at.Position != 17 {
		t.Fatal("paused position moved")
	}
	if _, e = s.Join("guest", r.Code); e != nil {
		t.Fatal(e)
	}
	chat, e := s.Chat("guest", r.Code, " hello ")
	if e != nil || len(chat.Messages) != 1 || chat.Messages[0].Text != "hello" {
		t.Fatal("chat failed")
	}
	if _, e = s.Chat("guest", r.Code, "spam"); !errors.Is(e, ErrWatchBusy) {
		t.Fatalf("chat rate limit: %v", e)
	}
	chat.Messages[0].Text = "tampered"
	at, _ = s.Watch(context.Background(), "host", r.Code, 0, false)
	if at.Messages[0].Text != "hello" {
		t.Fatal("snapshot aliases service memory")
	}
}
func TestWatchPartyRevisionWake(t *testing.T) {
	s := NewWatchPartyService(50)
	r := partyCreate(t, s, 5)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	type result struct {
		r WatchPartySnapshot
		e error
	}
	ch := make(chan result, 1)
	go func() { a, e := s.Watch(ctx, "host", r.Code, r.Revision, true); ch <- result{a, e} }()
	// Wait until the watch actually registered, not an arbitrary sleep.
	deadline := time.Now().Add(time.Second)
	for {
		s.mu.Lock()
		waiting := s.rooms[r.Code].members["host"].polling
		s.mu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("watch did not register")
		}
		time.Sleep(time.Millisecond)
	}
	if _, e := s.Watch(ctx, "host", r.Code, r.Revision, true); !errors.Is(e, ErrWatchBusy) {
		t.Fatalf("duplicate long poll: %v", e)
	}
	if _, e := s.Join("guest", r.Code); e != nil {
		t.Fatal(e)
	}
	select {
	case got := <-ch:
		if got.e != nil || got.r.Revision <= r.Revision || len(got.r.Members) != 2 {
			t.Fatalf("bad wake: %+v", got)
		}
	case <-ctx.Done():
		t.Fatal("watch failed to wake")
	}
}
func TestWatchPartyExpiryAndLimits(t *testing.T) {
	s := NewWatchPartyService(8)
	now := time.Now()
	s.now = func() time.Time { return now }
	if _, e := s.Create("host", "invalid", 5); !errors.Is(e, ErrWatchInvalid) {
		t.Fatal(e)
	}
	if _, e := s.Create("host", partyTestVideo, 9); !errors.Is(e, ErrWatchInvalid) {
		t.Fatal(e)
	}
	if s.MaxMembers() != 8 {
		t.Fatal("configuration ignored")
	}
	r := partyCreate(t, s, 8)
	if _, e := s.Join("guest", r.Code); e != nil {
		t.Fatal(e)
	}
	now = now.Add(60 * time.Second)
	if _, e := s.Watch(context.Background(), "host", r.Code, 0, false); e != nil {
		t.Fatal(e)
	}
	now = now.Add(31 * time.Second)
	at, e := s.Watch(context.Background(), "host", r.Code, 0, false)
	if e != nil || len(at.Members) != 1 {
		t.Fatalf("stale guest not removed: %+v %v", at, e)
	}
	now = now.Add(91 * time.Second)
	if _, e = s.Join("guest", r.Code); !errors.Is(e, ErrWatchMissing) {
		t.Fatalf("host lease expiry: %v", e)
	}
}

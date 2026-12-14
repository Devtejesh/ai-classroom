package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Rooms are intentionally ephemeral and single-instance. No LLM or video relay.
const (
	WatchPartyDefaultMax = 50
	WatchPartyHardMax    = 100
	watchPartyMaxRooms   = 30
	watchPartyMaxSeats   = 200
	watchPartyLease      = 90 * time.Second
	watchPartyLifetime   = 6 * time.Hour
	watchPartyWait       = 20 * time.Second
)

var (
	ErrWatchInvalid   = errors.New("invalid watch party request")
	ErrWatchMissing   = errors.New("room expired or not found")
	ErrWatchForbidden = errors.New("join this room first; playback is host-only")
	ErrWatchFull      = errors.New("room or server capacity reached")
	ErrWatchConflict  = errors.New("leave your existing room first")
	ErrWatchBusy      = errors.New("too many requests; try again shortly")
	watchPartyVideoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	watchPartyCode    = regexp.MustCompile(`^[a-f0-9]{16}$`)
)

type WatchPartyMember struct {
	Seat int    `json:"seat"`
	Name string `json:"name"`
	Host bool   `json:"host"`
}
type WatchPartyMessage struct {
	ID   uint64    `json:"id"`
	Seat int       `json:"seat"`
	Name string    `json:"name"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}
type WatchPartySnapshot struct {
	Code      string              `json:"code"`
	VideoID   string              `json:"video_id"`
	Capacity  int                 `json:"capacity"`
	Position  float64             `json:"position"`
	Playing   bool                `json:"playing"`
	Revision  uint64              `json:"revision"`
	IsHost    bool                `json:"is_host"`
	You       int                 `json:"you"`
	Members   []WatchPartyMember  `json:"members"`
	Messages  []WatchPartyMessage `json:"messages"`
	ExpiresAt time.Time           `json:"expires_at"`
}
type watchPartyMemberState struct {
	member                      WatchPartyMember
	seen, lastControl, lastChat, lastMedia time.Time
	polling                     bool
}
type watchPartyRoom struct {
	code, video, host   string
	capacity, nextSeat  int
	created, changedAt  time.Time
	position            float64
	playing             bool
	revision, messageID uint64
	members             map[string]*watchPartyMemberState
	blocked             map[string]bool
	messages            []WatchPartyMessage
	changed             chan struct{}
}
type WatchPartyService struct {
	mu    sync.Mutex
	rooms map[string]*watchPartyRoom
	max   int
	now   func() time.Time
}

func NewWatchPartyService(max int) *WatchPartyService {
	if max < 2 || max > WatchPartyHardMax {
		max = WatchPartyDefaultMax
	}
	return &WatchPartyService{rooms: make(map[string]*watchPartyRoom), max: max, now: time.Now}
}
func (s *WatchPartyService) MaxMembers() int { return s.max }
func (r *watchPartyRoom) notify()            { r.revision++; close(r.changed); r.changed = make(chan struct{}) }
func (s *WatchPartyService) removeLocked(code string, r *watchPartyRoom) {
	delete(s.rooms, code)
	close(r.changed)
}
func (s *WatchPartyService) pruneLocked(now time.Time) {
	for code, r := range s.rooms {
		h := r.members[r.host]
		if h == nil || now.Sub(h.seen) > watchPartyLease || now.Sub(r.created) >= watchPartyLifetime {
			s.removeLocked(code, r)
			continue
		}
		changed := false
		for uid, m := range r.members {
			if uid != r.host && now.Sub(m.seen) > watchPartyLease {
				delete(r.members, uid)
				changed = true
			}
		}
		if changed {
			r.notify()
		}
	}
}
func (s *WatchPartyService) activeLocked(uid string) (string, int) {
	var active string
	seats := 0
	for code, r := range s.rooms {
		seats += len(r.members)
		if r.members[uid] != nil {
			active = code
		}
	}
	return active, seats
}
func (r *watchPartyRoom) positionAt(now time.Time) float64 {
	p := r.position
	if r.playing {
		p += math.Max(0, now.Sub(r.changedAt).Seconds())
	}
	return math.Min(p, 86400)
}
func (r *watchPartyRoom) snapshot(uid string, now time.Time) WatchPartySnapshot {
	members := make([]WatchPartyMember, 0, len(r.members))
	for _, m := range r.members {
		members = append(members, m.member)
	}
	sort.Slice(members, func(i, j int) bool { return members[i].Seat < members[j].Seat })
	messages := append([]WatchPartyMessage{}, r.messages...)
	return WatchPartySnapshot{Code: r.code, VideoID: r.video, Capacity: r.capacity, Position: r.positionAt(now), Playing: r.playing, Revision: r.revision, IsHost: r.host == uid, You: r.members[uid].member.Seat, Members: members, Messages: messages, ExpiresAt: r.created.Add(watchPartyLifetime)}
}
func (s *WatchPartyService) Create(uid, video string, capacity int) (WatchPartySnapshot, error) {
	if uid == "" || !watchPartyVideoID.MatchString(video) || capacity < 2 || capacity > s.max {
		return WatchPartySnapshot{}, ErrWatchInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.pruneLocked(now)
	active, seats := s.activeLocked(uid)
	if active != "" {
		return WatchPartySnapshot{}, ErrWatchConflict
	}
	if len(s.rooms) >= watchPartyMaxRooms || seats >= watchPartyMaxSeats {
		return WatchPartySnapshot{}, ErrWatchFull
	}
	var code string
	for {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return WatchPartySnapshot{}, err
		}
		code = hex.EncodeToString(raw[:])
		if s.rooms[code] == nil {
			break
		}
	}
	r := &watchPartyRoom{code: code, video: video, host: uid, capacity: capacity, nextSeat: 2, created: now, changedAt: now, revision: 1, members: map[string]*watchPartyMemberState{uid: {member: WatchPartyMember{Seat: 1, Name: "Host", Host: true}, seen: now}}, changed: make(chan struct{})}
	s.rooms[code] = r
	return r.snapshot(uid, now), nil
}
func (s *WatchPartyService) Join(uid, code string) (WatchPartySnapshot, error) {
	if uid == "" || !watchPartyCode.MatchString(code) {
		return WatchPartySnapshot{}, ErrWatchInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.pruneLocked(now)
	r := s.rooms[code]
	if r == nil {
		return WatchPartySnapshot{}, ErrWatchMissing
	}
	if r.blocked[uid] {
		return WatchPartySnapshot{}, ErrWatchForbidden
	}
	if m := r.members[uid]; m != nil {
		m.seen = now
		return r.snapshot(uid, now), nil
	}
	active, seats := s.activeLocked(uid)
	if active != "" {
		return WatchPartySnapshot{}, ErrWatchConflict
	}
	if len(r.members) >= r.capacity || seats >= watchPartyMaxSeats {
		return WatchPartySnapshot{}, ErrWatchFull
	}
	seat := r.nextSeat
	r.nextSeat++
	r.members[uid] = &watchPartyMemberState{member: WatchPartyMember{Seat: seat, Name: "Member", Host: false}, seen: now}
	r.notify()
	return r.snapshot(uid, now), nil
}
func (s *WatchPartyService) memberLocked(uid, code string, now time.Time) (*watchPartyRoom, *watchPartyMemberState, error) {
	s.pruneLocked(now)
	if !watchPartyCode.MatchString(code) {
		return nil, nil, ErrWatchInvalid
	}
	r := s.rooms[code]
	if r == nil {
		return nil, nil, ErrWatchMissing
	}
	m := r.members[uid]
	if m == nil {
		return nil, nil, ErrWatchForbidden
	}
	return r, m, nil
}

// Watch waits for a room revision change or heartbeat timeout. One pending wait per member.
func (s *WatchPartyService) Watch(ctx context.Context, uid, code string, after uint64, wait bool) (WatchPartySnapshot, error) {
	s.mu.Lock()
	now := s.now()
	r, m, err := s.memberLocked(uid, code, now)
	if err != nil {
		s.mu.Unlock()
		return WatchPartySnapshot{}, err
	}
	m.seen = now
	if !wait || after != r.revision {
		out := r.snapshot(uid, now)
		s.mu.Unlock()
		return out, nil
	}
	if m.polling {
		s.mu.Unlock()
		return WatchPartySnapshot{}, ErrWatchBusy
	}
	m.polling = true
	changed := r.changed
	s.mu.Unlock()
	timer := time.NewTimer(watchPartyWait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-changed:
	case <-timer.C:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m.polling = false
	if err := ctx.Err(); err != nil {
		return WatchPartySnapshot{}, err
	}
	now = s.now()
	r, m, err = s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	m.seen = now
	return r.snapshot(uid, now), nil
}
func (s *WatchPartyService) Control(uid, code, action string, position float64) (WatchPartySnapshot, error) {
	if (action != "play" && action != "pause" && action != "seek") || math.IsNaN(position) || math.IsInf(position, 0) || position < 0 || position > 86400 {
		return WatchPartySnapshot{}, ErrWatchInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	r, m, err := s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	if r.host != uid {
		return WatchPartySnapshot{}, ErrWatchForbidden
	}
	if !m.lastControl.IsZero() && now.Sub(m.lastControl) < 250*time.Millisecond {
		return WatchPartySnapshot{}, ErrWatchBusy
	}
	m.lastControl = now
	m.seen = now
	r.position = position
	r.changedAt = now
	if action == "play" {
		r.playing = true
	}
	if action == "pause" {
		r.playing = false
	}
	r.notify()
	return r.snapshot(uid, now), nil
}
func (s *WatchPartyService) Chat(uid, code, text string) (WatchPartySnapshot, error) {
	text = strings.TrimSpace(text)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 500 {
		return WatchPartySnapshot{}, ErrWatchInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	r, m, err := s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	if !m.lastChat.IsZero() && now.Sub(m.lastChat) < 800*time.Millisecond {
		return WatchPartySnapshot{}, ErrWatchBusy
	}
	m.lastChat = now
	m.seen = now
	r.messageID++
	r.messages = append(r.messages, WatchPartyMessage{ID: r.messageID, Seat: m.member.Seat, Name: m.member.Name, Text: text, At: now.UTC()})
	if len(r.messages) > 50 {
		r.messages = append([]WatchPartyMessage(nil), r.messages[len(r.messages)-50:]...)
	}
	r.notify()
	return r.snapshot(uid, now), nil
}
func (s *WatchPartyService) Leave(uid, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, _, err := s.memberLocked(uid, code, s.now())
	if err != nil {
		return err
	}
	if r.host == uid {
		s.removeLocked(code, r)
	} else {
		delete(r.members, uid)
		r.notify()
	}
	return nil
}

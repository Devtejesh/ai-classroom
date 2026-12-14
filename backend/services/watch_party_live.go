package services

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Authenticated display names are set by the HTTP handler, never by a client body.
func (s *WatchPartyService) SetDisplayName(uid, code, name string) (WatchPartySnapshot, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) {
		name = "Participant"
	}
	runes := []rune(name)
	if len(runes) > 60 {
		name = string(runes[:60])
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	r, m, err := s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	if m.member.Name != name {
		m.member.Name = name
		r.notify()
	}
	m.seen = now
	return r.snapshot(uid, now), nil
}

// Media authorization is limited to existing members of a small private room.
// Do not extend the membership lease here: the playback heartbeat owns it.
func (s *WatchPartyService) MediaAccess(uid, code string, max int) (WatchPartySnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	r, _, err := s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	if r.capacity > max {
		return WatchPartySnapshot{}, ErrWatchFull
	}
	return r.snapshot(uid, now), nil
}

// Remove a guest and prevent them from joining this room again. No public discovery.
func (s *WatchPartyService) RemoveGuest(uid, code string, seat int) (WatchPartySnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	r, _, err := s.memberLocked(uid, code, now)
	if err != nil {
		return WatchPartySnapshot{}, err
	}
	if r.host != uid || seat <= 1 {
		return WatchPartySnapshot{}, ErrWatchForbidden
	}
	for id, m := range r.members {
		if m.member.Seat == seat {
			if len(r.blocked) >= watchPartyMaxSeats {
				return WatchPartySnapshot{}, ErrWatchBusy
			}
			if r.blocked == nil {
				r.blocked = make(map[string]bool)
			}
			r.blocked[id] = true
			delete(r.members, id)
			r.notify()
			return r.snapshot(uid, now), nil
		}
	}
	return WatchPartySnapshot{}, ErrWatchMissing
}

// ActiveMediaRooms is used by the bounded media cleanup loop. Expired rooms are pruned.
func (s *WatchPartyService) ActiveMediaRooms() map[string]map[int]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(s.now())
	out := map[string]map[int]bool{}
	for code, r := range s.rooms {
		seats := map[int]bool{}
		for _, m := range r.members {
			seats[m.member.Seat] = true
		}
		out[code] = seats
	}
	return out
}

// Used to bound credential issuance per member independently of playback/chat.
func (s *WatchPartyService) AllowMediaToken(uid, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	_, m, e := s.memberLocked(uid, code, now)
	if e != nil {
		return e
	}
	if !m.lastMedia.IsZero() && now.Sub(m.lastMedia) < 3*time.Second {
		return ErrWatchBusy
	}
	m.lastMedia = now
	return nil
}

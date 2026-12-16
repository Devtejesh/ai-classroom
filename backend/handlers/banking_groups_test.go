package handlers

import (
	"ai-classroom/backend/banking"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestBankingGroupPhase(t *testing.T) {
	now := time.Now()
	g := bankGroupState{Created: now, Members: []bankGroupMember{{User: 2}, {User: 8}}}
	if g.phase(now) != "lobby" || g.member(2) != 0 || g.member(8) != 1 || g.member(3) != -1 {
		t.Fatal("lobby or membership")
	}
	if g.phase(now.Add(3*time.Hour)) != "closed" {
		t.Fatal("stale lobby")
	}
	end := now.Add(time.Minute)
	g.Deadline = &end
	if g.phase(now) != "running" || g.phase(end) != "closed" {
		t.Fatal("deadline")
	}
}
func TestBankingGroupPublicAttempt(t *testing.T) {
	p := banking.Build("IBPS PO", "Prelims", "Easy")
	end := time.Now().Add(time.Minute)
	p.CloseAt = &end
	a := banking.Attempt{Paper: p, Deadline: end, Answers: map[string]int{}}
	b, _ := json.Marshal(a.Public())
	for _, key := range []string{`"correct":`, `"explanation":`, `"concept":`} {
		if strings.Contains(string(b), key) {
			t.Fatal("answer key leaked: " + key)
		}
	}
	if err := a.Save(p.Questions[0].ID, 0, end); err == nil {
		t.Fatal("answer accepted after deadline")
	}
}

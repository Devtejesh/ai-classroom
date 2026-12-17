package handlers

import (
	"ai-classroom/backend/banking"
	"testing"
)

func TestReviewV82CacheScope(t *testing.T) {
	a := banking.Attempt{Paper: banking.Paper{ID: "paper-1"}}
	q := banking.Question{ID: "q1"}
	p := reviewPayload{Question: "Calculate 20% of 50", Options: []string{"10", "20"}, SourceAnswer: "10", Mode: "solution", Language: "en"}
	first := reviewCacheKey(a, q, p, 1)
	if first != reviewCacheKey(a, q, p, 2) {
		t.Fatal("generic same-paper explanation should be reusable")
	}
	a.Paper.ID = "paper-2"
	if first == reviewCacheKey(a, q, p, 1) {
		t.Fatal("different paper leaked into cache")
	}
	a.Paper.ID = "paper-1"
	p.Language = "te"
	if first == reviewCacheKey(a, q, p, 1) {
		t.Fatal("different language collided")
	}
	p.Language = "en"
	p.Mode = "doubt"
	p.Doubt = "Why?"
	if reviewCacheKey(a, q, p, 1) == reviewCacheKey(a, q, p, 2) {
		t.Fatal("personal doubt shared across users")
	}
	p.Mode = "solution"
	p.Doubt = ""
	p.SourceAnswer = "20"
	if first == reviewCacheKey(a, q, p, 1) {
		t.Fatal("different source key collided")
	}
}
func TestReviewV82Config(t *testing.T) {
	t.Setenv("BANKING_TUTOR_URL", "https://example.org/api/tutor")
	u, e := reviewURL()
	if e != nil || u != "https://example.org/api/banking/review-tutor" {
		t.Fatalf("bad url %s %v", u, e)
	}
	t.Setenv("BANKING_TUTOR_URL", "https://example.org/api/tutor?key=abc")
	if _, e := reviewURL(); e == nil {
		t.Fatal("query URL accepted")
	}
	t.Setenv("BANKING_REVIEW_USER_DAILY", "invalid")
	if reviewLimit("BANKING_REVIEW_USER_DAILY", 5, 100) != 5 {
		t.Fatal("invalid default")
	}
	t.Setenv("BANKING_REVIEW_USER_DAILY", "9")
	if reviewLimit("BANKING_REVIEW_USER_DAILY", 5, 100) != 9 {
		t.Fatal("limit ignored")
	}
}

func TestReviewV82MissingExplanation(t *testing.T) {
	if reviewHasStored("No reviewed explanation supplied.") || reviewHasStored("  ") {
		t.Fatal("missing explanation treated as available")
	}
	if !reviewHasStored("20% of 50 = 10") {
		t.Fatal("valid solution ignored")
	}
}

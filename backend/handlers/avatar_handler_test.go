package handlers

import (
	"math"
	"strings"
	"testing"
)

func TestAvatarPreferences(t *testing.T) {
	good := avatarPreferences{Role: "python_backend_engineer", Experience: "fresher", Difficulty: "medium", MaxQuestions: 3}
	if !validPreferences(&good) {
		t.Fatal("valid preferences rejected")
	}
	for _, bad := range []avatarPreferences{
		{Role: "unknown", Experience: "fresher", Difficulty: "easy", MaxQuestions: 3},
		{Role: "go_backend_engineer", Experience: "fresher", Difficulty: "easy", MaxQuestions: 31},
		{Role: "go_backend_engineer", Experience: "fresher", Difficulty: "impossible", MaxQuestions: 3},
	} {
		if validPreferences(&bad) {
			t.Fatal("invalid preferences accepted")
		}
	}
	if validPreferences(nil) {
		t.Fatal("missing preferences accepted")
	}
}
func TestAvatarTranscriptLimits(t *testing.T) {
	if !validateSegments([]avatarSegment{{Start: 0, End: 2, Text: "A valid lesson."}}) {
		t.Fatal("valid transcript rejected")
	}
	for _, bad := range [][]avatarSegment{
		nil, {{Start: 3, End: 1, Text: "Invalid"}}, {{Start: -1, End: 2, Text: "Invalid"}},
		{{Start: 0, End: 1, Text: strings.Repeat("x", 12001)}}, {{Start: 0, End: 0, Text: ""}},
	} {
		if validateSegments(bad) {
			t.Fatal("invalid transcript accepted")
		}
	}
	invalid := math.NaN()
	if validTimestamp(&invalid) {
		t.Fatal("non-finite timestamp accepted")
	}
}

package banking

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestDraft(t *testing.T) {
	qs := ParseDraft("1. What is 2+2?\nA. 3\nB. 4\n2. Choose a vowel.\n(A) B\n(B) A\nAnswer key\n1. B")
	if len(qs) != 2 || qs[0].Correct != 1 || qs[1].Correct != -1 || len(qs[1].Options) != 2 {
		t.Fatal(qs)
	}
	p := Paper{ID: "private", Exam: "IBPS PO", Stage: "Prelims", Level: "Easy", Duration: 60, Questions: qs}
	if e := ValidatePrivate(p); e != nil {
		t.Fatal(e)
	}
	a := Attempt{Paper: p, Answers: map[string]int{"q1": 1, "q2": 0}, Deadline: time.Now().Add(time.Minute)}
	r := a.Result()
	if r.Score != 1 || r.Correct != 1 || r.Ungraded != 1 || r.Wrong != 0 || len(r.Weak) != 0 || r.Review[1].Status != "ungraded" {
		t.Fatal(r)
	}
	b, _ := json.Marshal(a.Public())
	if strings.Contains(string(b), `"correct"`) || strings.Contains(string(b), `"explanation"`) {
		t.Fatal("public answer key leak")
	}
}
func TestInlineAndShared(t *testing.T) {
	text := "Total Questions: 3\nComposite Duration: 45 Minutes\nSection 1: Reasoning Ability\nDirections (Q1–Q2): Read this context.\nCommon data.\nQ1. First question?\n(1) A   (2) B   (3) C\n(4) D  (5) E\nCorrect Answer: (2) B\nQ2. Second question? (1) One (2) Two\nCorrect Answer: (1) One\nSection 2: Numerical Ability\nQ3. Third question?\n(1) 3 (2) 4\nAnswer key\n1. B 2. A 3. B"
	qs := ParseDraft(text)
	if len(qs) != 3 || len(qs[0].Options) != 5 || len(qs[1].Options) != 2 || qs[2].Correct != 1 || qs[0].Correct != 1 || qs[1].Correct != 0 {
		t.Fatal(qs)
	}
	if !strings.Contains(qs[1].Text, "Common data") || strings.Contains(qs[2].Text, "Common data") || qs[2].Section != "Numerical Ability" {
		t.Fatal(qs)
	}
	n, d := DraftMetadata(text)
	if n != 3 || d != 45 {
		t.Fatal(n, d)
	}
}
func TestNoKeyNoWeakness(t *testing.T) {
	q := Question{ID: "q1", Text: "Which one?", Section: "General", Concept: "Unclassified", Options: []string{"A", "B"}, Correct: -1, Explanation: "No key"}
	a := Attempt{Paper: Paper{Questions: []Question{q}}, Answers: map[string]int{"q1": 1}}
	r := a.Result()
	if r.Ungraded != 1 || r.Score != 0 || r.Wrong != 0 || len(r.Weak) != 0 {
		t.Fatal(r)
	}
}
func TestInvalidVisual(t *testing.T) {
	p := Paper{Questions: []Question{{ID: "q1"}}, Images: map[string][]string{"q1": {"https://example.com/a.png"}}}
	if ValidateImagePayload(p) == nil {
		t.Fatal("external image accepted")
	}
}

// Optional local regression against the uploader's own paper. No third-party PDF or questions are bundled.
func TestUserPDFRegression(t *testing.T) {
	path := os.Getenv("BANKING_REGRESSION_PDF")
	if path == "" {
		t.Skip("set BANKING_REGRESSION_PDF to the supplied RRB paper to run this regression")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, "pdftotext", "-layout", path, "-").Output()
	if e != nil {
		t.Fatal(e)
	}
	qs := ParseDraft(string(out))
	if len(qs) != 80 {
		t.Fatalf("got %d questions", len(qs))
	}
	for _, q := range qs {
		if len(q.Options) != 5 || q.Correct < 0 || q.Correct >= 5 || strings.Contains(q.Text, "Correct Answer:") {
			t.Fatalf("invalid %s", q.ID)
		}
	}
	imgs, w, e := PDFVisuals(ctx, path, qs)
	if e != nil || len(w) > 0 {
		t.Fatal(w, e)
	}
	for _, i := range []int{41, 42, 43, 44, 45, 68, 69, 70, 71, 72, 73} {
		if len(imgs[fmt.Sprintf("q%d", i)]) == 0 {
			t.Fatalf("missing visual Q%d", i)
		}
	}
	for i, v := range map[int]string{55: "11²", 56: "?²", 59: "18²", 61: "4³", 65: "41²"} {
		if !strings.Contains(qs[i-1].Text, v) {
			t.Fatalf("Q%d missing %s: %s", i, v, qs[i-1].Text)
		}
	}
	n, d := DraftMetadata(string(out))
	exam, stage := DetectExam(string(out))
	if n != 80 || d != 45 || exam != "RRB Office Assistant" || stage != "Prelims" {
		t.Fatal(n, d, exam, stage)
	}
	if qs[0].Section != "Reasoning Ability" || qs[40].Section != "Numerical Ability" {
		t.Fatal(qs[0].Section, qs[40].Section)
	}
	if e := ValidatePrivate(Paper{ID: "regression", Exam: exam, Stage: stage, Level: "Exam level", Duration: d * 60, Questions: qs, Images: imgs}); e != nil {
		t.Fatal(e)
	}
	a := Attempt{Paper: Paper{Questions: qs, Images: imgs}}
	raw, _ := json.Marshal(a.Public())
	if strings.Contains(string(raw), `"correct"`) || strings.Contains(string(raw), `"explanation"`) {
		t.Fatal("public key leak")
	}
	t.Log("80 questions / 400 options / 80 keys; 11 visual question references; source metadata and superscripts preserved")
}

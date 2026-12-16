package banking

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestExam(t *testing.T) {
	p := Build("IBPS PO", "Prelims", "Easy")
	a := Attempt{Paper: p, Answers: map[string]int{}, Deadline: time.Now().Add(time.Minute)}
	b, _ := json.Marshal(a.Public())
	if strings.Contains(string(b), `"correct"`) || strings.Contains(string(b), `"explanation"`) {
		t.Fatal("key leaked")
	}
	if a.Save("q1", 1, time.Now()) != nil || a.Save("q2", 0, time.Now()) != nil {
		t.Fatal("save")
	}
	r := a.Result()
	if r.Score != .75 || r.Correct != 1 || r.Wrong != 1 {
		t.Fatal(r)
	}
	if a.Save("q1", 2, a.Deadline) == nil {
		t.Fatal("late answer")
	}
	a.Submitted = true
	if a.Save("q1", 2, time.Now()) == nil {
		t.Fatal("submitted answer")
	}
}
func TestCatalogue(t *testing.T) {
	if len(Catalogue()) != 36 {
		t.Fatal("catalogue")
	}
	for _, p := range Catalogue() {
		seen := map[string]bool{}
		for _, q := range p.Questions {
			if seen[q.ID] || q.Correct < 0 || q.Correct >= len(q.Options) {
				t.Fatal(q)
			}
			seen[q.ID] = true
		}
	}
}
func TestPractice(t *testing.T) {
	for _, c := range []string{"Percentages", "Arithmetic sequences", "Subject-verb agreement", "Articles", "Banking fundamentals"} {
		qs := Practice(c, 0)
		if len(qs) < 2 {
			t.Fatal(c)
		}
		for _, q := range qs {
			if q.Concept != c || q.Correct < 0 || q.Correct >= len(q.Options) {
				t.Fatal(q)
			}
			for _, old := range Build("IBPS PO", "Mains", "Easy").Questions {
				if q.Text == old.Text {
					t.Fatal("duplicate", q.Text)
				}
			}
		}
	}
}
func TestShuffle(t *testing.T) {
	p := Build("IBPS PO", "Mains", "Hard")
	keys := map[string]string{}
	for _, q := range p.Questions {
		keys[q.ID] = q.Options[q.Correct]
	}
	if e := ShuffleOptions(&p); e != nil {
		t.Fatal(e)
	}
	for _, q := range p.Questions {
		if q.Options[q.Correct] != keys[q.ID] {
			t.Fatal("answer changed")
		}
	}
}
func TestImportedValidation(t *testing.T) {
	p := Build("IBPS PO", "Mains", "Hard")
	p.Source = "Original authored sample"
	p.Rights = "Author-owned"
	p.Reviewer = "Test reviewer"
	if e := ValidatePaper(p); e != nil {
		t.Fatal(e)
	}
	p.Questions[0].Options[0] = p.Questions[0].Options[1]
	if ValidatePaper(p) == nil {
		t.Fatal("duplicate accepted")
	}
}

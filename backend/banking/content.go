package banking

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
)

// LoadPapers reads a reviewed, rights-cleared JSON catalogue. Invalid content is rejected.
// A zero path means no external papers; demonstration mocks remain available.
func LoadPapers(path string) ([]Paper, error) {
	if path == "" {
		return nil, nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 10<<20+1))
	if e != nil {
		return nil, e
	}
	if len(b) > 10<<20 {
		return nil, fmt.Errorf("catalogue too large")
	}
	var ps []Paper
	if e = json.Unmarshal(b, &ps); e != nil {
		return nil, e
	}
	if len(ps) > 500 {
		return nil, fmt.Errorf("too many papers")
	}
	seen := map[string]bool{}
	for _, p := range Catalogue() {
		seen[p.ID] = true
	}
	for _, p := range ps {
		if seen[p.ID] {
			return nil, fmt.Errorf("duplicate paper ID: %s", p.ID)
		}
		seen[p.ID] = true
		if e = ValidatePaper(p); e != nil {
			return nil, fmt.Errorf("%s: %w", p.ID, e)
		}
	}
	return ps, nil
}
func ValidatePaper(p Paper) error {
	if strings.TrimSpace(p.ID) == "" || len(p.ID) > 150 || strings.TrimSpace(p.Exam) == "" || len(p.Exam) > 100 || (p.Stage != "Prelims" && p.Stage != "Mains") || p.Duration < 60 || p.Duration > 21600 || len(p.Questions) < 1 || len(p.Questions) > 300 {
		return fmt.Errorf("invalid paper metadata")
	}
	if p.Level != "Easy" && p.Level != "Medium" && p.Level != "Hard" && p.Level != "Exam level" {
		return fmt.Errorf("invalid difficulty")
	}
	if strings.TrimSpace(p.Source) == "" || strings.TrimSpace(p.Rights) == "" || strings.TrimSpace(p.Reviewer) == "" {
		return fmt.Errorf("source, rights and reviewer required")
	}
	if p.Kind != "original" && p.Kind != "licensed_pyq" && p.Kind != "memory_based" {
		return fmt.Errorf("invalid content kind")
	}
	if p.Kind == "licensed_pyq" && (p.Year < 2000 || p.Year > 2100 || p.Shift == "") {
		return fmt.Errorf("year and shift required for licensed PYQ")
	}
	seen := map[string]bool{}
	for _, q := range p.Questions {
		if strings.TrimSpace(q.ID) == "" || seen[q.ID] || strings.TrimSpace(q.Text) == "" || strings.TrimSpace(q.Concept) == "" || strings.TrimSpace(q.Section) == "" || strings.TrimSpace(q.Explanation) == "" || len(q.Options) < 2 || len(q.Options) > 6 || q.Correct < 0 || q.Correct >= len(q.Options) {
			return fmt.Errorf("invalid question %s", q.ID)
		}
		seen[q.ID] = true
		options := map[string]bool{}
		for _, o := range q.Options {
			k := strings.ToLower(strings.TrimSpace(o))
			if k == "" || options[k] {
				return fmt.Errorf("invalid duplicate/empty option: %s", q.ID)
			}
			options[k] = true
		}
	}
	return nil
}

// ShuffleOptions preserves the answer key while avoiding a fixed correct-option pattern.
func ShuffleOptions(p *Paper) error {
	for i := range p.Questions {
		q := &p.Questions[i]
		for j := len(q.Options) - 1; j > 0; j-- {
			v, e := rand.Int(rand.Reader, big.NewInt(int64(j+1)))
			if e != nil {
				return e
			}
			k := int(v.Int64())
			q.Options[j], q.Options[k] = q.Options[k], q.Options[j]
			if q.Correct == j {
				q.Correct = k
			} else if q.Correct == k {
				q.Correct = j
			}
		}
	}
	return nil
}

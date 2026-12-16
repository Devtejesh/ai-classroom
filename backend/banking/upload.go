package banking

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var numberLine = regexp.MustCompile(`(?i)^\s*(?:Q\s*)?(\d{1,3})[.)]\s*(.+)$`)
var optionMarker = regexp.MustCompile(`(?i)(?:^|[\t ]+)(?:\(([A-F1-6])\)|([A-F])[.)])\s*`)
var answerLine = regexp.MustCompile(`(?i)^\s*(?:correct\s+answer|answer|ans)\s*[:.\-]\s*\(?([A-F1-6])\)?(?:\s|$|[.)])`)
var sectionLine = regexp.MustCompile(`(?i)^Section\s+\d+\s*:\s*(.+)$`)
var directionLine = regexp.MustCompile(`(?i)^Directions?\s*\(\s*Q?\s*(\d+)\s*[–—-]\s*Q?\s*(\d+)\s*\)\s*[:.]?`)
var durationLine = regexp.MustCompile(`(?i)(?:composite\s+duration|duration|time\s+allowed)\s*:\s*(\d{1,3})`)
var separateKey = regexp.MustCompile(`(?i)(?:^|[\s,;])(?:Q\s*)?(\d{1,3})\s*[.)\-:]\s*\(?([A-F1-6])\)?(?:[\s,;]|$)`)
var totalLine = regexp.MustCompile(`(?i)total\s+questions\s*:\s*(\d{1,3})`)

func DraftMetadata(text string) (int, int) {
	n, d := 0, 0
	if m := durationLine.FindStringSubmatch(text); m != nil {
		d, _ = strconv.Atoi(m[1])
	}
	if m := totalLine.FindStringSubmatch(text); m != nil {
		n, _ = strconv.Atoi(m[1])
	}
	return n, d
}
func optionIndex(s string) int {
	if s == "" {
		return -1
	}
	c := strings.ToUpper(s)[0]
	if c >= '1' && c <= '6' {
		return int(c - '1')
	}
	return int(c - 'A')
}
func classify(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.Contains(s, "time and work") || strings.Contains(s, "working alone") || strings.Contains(s, "finish a piece of work"):
		return "Time and work"
	case strings.Contains(s, "depreciates") || strings.Contains(s, "increased by") && strings.Contains(s, "decreased by"):
		return "Successive percentages"
	case strings.Contains(s, "subject-verb"):
		return "Subject-verb agreement"
	case strings.Contains(s, "bar graph") || strings.Contains(s, "following table"):
		return "Data interpretation"
	case strings.Contains(s, "conclusions") && strings.Contains(s, "statements"):
		return "Syllogisms"
	case strings.Contains(s, "seated") || strings.Contains(s, "sit in a row"):
		return "Seating arrangement"
	case strings.Contains(s, "wrong number"):
		return "Wrong number series"
	case strings.Contains(s, "question mark"):
		return "Simplification"
	case strings.Contains(s, "profit") || strings.Contains(s, "discount"):
		return "Profit and loss"
	}
	return "Unclassified"
}

// Parses source keys, never invents them. Shared directions are copied into each stem.
func ParseDraft(text string) []Question {
	out := []Question{}
	var q *Question
	section := "General"
	passage := ""
	start, end := 0, 0
	inPassage := false
	afterAnswer := false
	keyMode := false
	explanationMode := false
	sourceIndices := map[int]int{}
	nextOpt := 0
	num := 0
	flush := func() {
		if q == nil {
			return
		}
		if q.Correct >= len(q.Options) {
			q.Correct = -1
		}
		if num >= start && num <= end && passage != "" {
			q.Text = strings.TrimSpace(passage) + "\n\n" + q.Text
		}
		q.Concept = classify(q.Text)
		if q.Explanation == "" {
			q.Explanation = "No reviewed explanation supplied."
		}
		sourceIndices[num] = len(out)
		out = append(out, *q)
		q = nil
	}
	for _, raw := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(text, "\r", ""), "\f", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(strings.ToLower(line), "www.") {
			continue
		}
		if strings.EqualFold(line, "Answer key") || strings.EqualFold(line, "Answers") || strings.EqualFold(line, "Answer key:") {
			flush()
			keyMode = true
			continue
		}
		if keyMode {
			for _, m := range separateKey.FindAllStringSubmatch(strings.NewReplacer(" ", "  ", ",", ", ", ";", "; ").Replace(line), -1) {
				n, _ := strconv.Atoi(m[1])
				idx, ok := sourceIndices[n]
				v := optionIndex(m[2])
				if ok && v >= 0 && v < len(out[idx].Options) {
					if out[idx].Correct >= 0 && out[idx].Correct != v {
						out[idx].Correct = -1
					} else {
						out[idx].Correct = v
					}
				}
			}
			continue
		}
		if m := sectionLine.FindStringSubmatch(line); m != nil && !strings.Contains(m[1], "Questions") {
			flush()
			section = strings.TrimSpace(m[1])
			passage = ""
			inPassage = false
			continue
		}
		if m := directionLine.FindStringSubmatch(line); m != nil {
			flush()
			start, _ = strconv.Atoi(m[1])
			end, _ = strconv.Atoi(m[2])
			passage = line
			inPassage = true
			continue
		}
		if m := numberLine.FindStringSubmatch(line); m != nil {
			flush()
			num, _ = strconv.Atoi(m[1])
			q = &Question{ID: fmt.Sprintf("q%d", len(out)+1), Section: section, Concept: "Unclassified", Text: m[2], Correct: -1, Options: []string{}}
			inPassage = false
			afterAnswer = false
			explanationMode = false
			nextOpt = 0
			// Handle multiple labeled options following a question on the same line.
			inline := optionMarker.FindAllStringSubmatchIndex(q.Text, -1)
			if len(inline) >= 2 {
				first := inline[0]
				idx := -1
				for j := 2; j <= 4; j += 2 {
					if first[j] >= 0 {
						idx = optionIndex(q.Text[first[j]:first[j+1]])
						break
					}
				}
				if idx == 0 && first[0] > 0 {
					line = strings.TrimSpace(q.Text[first[0]:])
					q.Text = strings.TrimSpace(q.Text[:first[0]])
				} else {
					continue
				}
			} else {
				continue
			}
		}
		if inPassage {
			passage += "\n" + line
			continue
		}
		if q == nil {
			continue
		}
		if m := answerLine.FindStringSubmatch(line); m != nil {
			q.Correct = optionIndex(m[1])
			afterAnswer = true
			continue
		}
		if afterAnswer {
			low := strings.ToLower(line)
			if strings.HasPrefix(low, "explanation:") || strings.HasPrefix(low, "solution:") {
				q.Explanation = strings.TrimSpace(line[strings.Index(line, ":")+1:])
				explanationMode = true
			} else if explanationMode {
				q.Explanation += "\n" + line
			}
			continue
		}
		ms := optionMarker.FindAllStringSubmatchIndex(line, -1)
		used := false
		for i, m := range ms {
			idx := -1
			for j := 2; j <= 4; j += 2 {
				if m[j] >= 0 {
					idx = optionIndex(line[m[j]:m[j+1]])
					break
				}
			}
			if idx != nextOpt {
				continue
			}
			if nextOpt == 0 && m[0] > 0 {
				q.Text += "\n" + strings.TrimSpace(line[:m[0]])
			}
			stop := len(line)
			if i+1 < len(ms) {
				stop = ms[i+1][0]
			}
			value := strings.TrimSpace(line[m[1]:stop])
			q.Options = append(q.Options, value)
			nextOpt++
			used = true
		}
		if used {
			continue
		}
		if len(q.Options) > 0 {
			q.Options[len(q.Options)-1] += " " + line
		} else {
			q.Text += "\n" + line
		}
	}
	flush()
	return out
}
func ValidatePrivate(p Paper) error {
	p.Kind = "original"
	p.Source = "Private user upload"
	p.Rights = "User confirmed private use"
	p.Reviewer = "User"
	// Validate structural integrity with temporary keys; unknown keys remain -1 in original.
	p.Questions = append([]Question(nil), p.Questions...)
	for i, q := range p.Questions {
		if q.Correct < -1 || q.Correct >= len(q.Options) {
			return fmt.Errorf("invalid answer for %s", q.ID)
		}
		if q.Correct == -1 {
			p.Questions[i].Correct = 0
		}
		if len(q.Text) > 16000 || len(q.Concept) > 100 || len(q.Section) > 100 || len(q.Explanation) > 8000 {
			return fmt.Errorf("question fields too long")
		}
		for _, o := range q.Options {
			if len(o) > 2000 {
				return fmt.Errorf("option too long")
			}
		}
	}
	if e := ValidateImagePayload(p); e != nil {
		return e
	}
	return ValidatePaper(p)
}

// Infer only clearly named banking exams from the title area; user can override.
func DetectExam(text string) (string, string) {
	head := strings.ToLower(text)
	if len(head) > 1800 {
		head = head[:1800]
	}
	exam, stage := "", ""
	switch {
	case strings.Contains(head, "rrb") && (strings.Contains(head, "clerk") || strings.Contains(head, "office assistant")):
		exam = "RRB Office Assistant"
	case strings.Contains(head, "rrb") && (strings.Contains(head, "officer scale i") || strings.Contains(head, "rrb po")):
		exam = "RRB Officer Scale I"
	case strings.Contains(head, "sbi") && strings.Contains(head, "clerk"):
		exam = "SBI Clerk"
	case strings.Contains(head, "sbi") && (strings.Contains(head, " po") || strings.Contains(head, "probationary officer")):
		exam = "SBI PO"
	case strings.Contains(head, "ibps") && (strings.Contains(head, "clerk") || strings.Contains(head, " csa")):
		exam = "IBPS Clerk (CSA)"
	case strings.Contains(head, "ibps") && (strings.Contains(head, " po") || strings.Contains(head, "probationary officer")):
		exam = "IBPS PO"
	}
	if strings.Contains(head, "prelims") && !strings.Contains(head, "mains") {
		stage = "Prelims"
	} else if strings.Contains(head, "mains") && !strings.Contains(head, "prelims") {
		stage = "Mains"
	}
	return exam, stage
}

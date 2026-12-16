package banking

import (
	"fmt"
	"time"
)

type Question struct {
	ID          string   `json:"id"`
	Section     string   `json:"section"`
	Concept     string   `json:"concept"`
	Text        string   `json:"text"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
}
type PublicQuestion struct {
	ID      string   `json:"id"`
	Section string   `json:"section"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}
type Paper struct {
	ID          string              `json:"id"`
	Exam        string              `json:"exam"`
	Stage       string              `json:"stage"`
	Level       string              `json:"level"`
	Duration    int                 `json:"duration"`
	Questions   []Question          `json:"questions"`
	Source      string              `json:"source,omitempty"`
	Kind        string              `json:"kind,omitempty"`
	Rights      string              `json:"rights,omitempty"`
	Reviewer    string              `json:"reviewer,omitempty"`
	Year        int                 `json:"year,omitempty"`
	Shift       string              `json:"shift,omitempty"`
	Title       string              `json:"title,omitempty"`
	Images      map[string][]string `json:"images,omitempty"`
	OrganizerID int64               `json:"organizer_id,omitempty"`
	CloseAt     *time.Time          `json:"close_at,omitempty"`
}
type Attempt struct {
	Paper     Paper          `json:"paper"`
	Answers   map[string]int `json:"answers"`
	Deadline  time.Time      `json:"deadline"`
	Submitted bool           `json:"submitted"`
	Warnings  int            `json:"warnings"`
}
type Review struct {
	Question Question `json:"question"`
	Answer   *int     `json:"answer"`
	Status   string   `json:"status"`
}
type Result struct {
	Ungraded int            `json:"ungraded"`
	Score    float64        `json:"score"`
	Correct  int            `json:"correct"`
	Wrong    int            `json:"wrong"`
	Skipped  int            `json:"skipped"`
	Review   []Review       `json:"review"`
	Weak     map[string]int `json:"weak"`
}

func (a Attempt) Public() map[string]any {
	qs := make([]PublicQuestion, 0, len(a.Paper.Questions))
	for _, q := range a.Paper.Questions {
		qs = append(qs, PublicQuestion{q.ID, q.Section, q.Text, q.Options})
	}
	return map[string]any{"questions": qs, "answers": a.Answers, "deadline": a.Deadline, "submitted": a.Submitted, "warnings": a.Warnings, "exam": a.Paper.Exam, "stage": a.Paper.Stage, "level": a.Paper.Level, "images": a.Paper.Images, "close_at": a.Paper.CloseAt}
}
func (a *Attempt) Save(id string, option int, now time.Time) error {
	if a.Submitted || !now.Before(a.Deadline) {
		return fmt.Errorf("exam ended")
	}
	for _, q := range a.Paper.Questions {
		if q.ID == id {
			if option == -1 {
				delete(a.Answers, id)
				return nil
			}
			if option < 0 || option >= len(q.Options) {
				return fmt.Errorf("invalid option")
			}
			if a.Answers == nil {
				a.Answers = map[string]int{}
			}
			a.Answers[id] = option
			return nil
		}
	}
	return fmt.Errorf("unknown question")
}
func (a Attempt) Result() Result {
	r := Result{Review: []Review{}, Weak: map[string]int{}}
	for _, q := range a.Paper.Questions {
		v, ok := a.Answers[q.ID]
		item := Review{Question: q, Status: "skipped"}
		if q.Correct < 0 || q.Correct >= len(q.Options) {
			item.Status = "ungraded"
			r.Ungraded++
			if ok {
				item.Answer = &v
			}
		} else if !ok {
			r.Skipped++
		} else {
			item.Answer = &v
			if v == q.Correct {
				r.Correct++
				item.Status = "correct"
			} else {
				r.Wrong++
				r.Weak[q.Concept]++
				item.Status = "wrong"
			}
		}
		r.Review = append(r.Review, item)
	}
	r.Score = float64(r.Correct) - float64(r.Wrong)*.25
	return r
}
func Catalogue() []Paper {
	out := []Paper{}
	for _, exam := range []string{"IBPS PO", "IBPS Clerk (CSA)", "SBI PO", "SBI Clerk", "RRB Officer Scale I", "RRB Office Assistant"} {
		for _, stage := range []string{"Prelims", "Mains"} {
			for _, level := range []string{"Easy", "Medium", "Hard"} {
				out = append(out, Build(exam, stage, level))
			}
		}
	}
	return out
}
func Build(exam, stage, level string) Paper {
	p := Paper{ID: exam + "/" + stage + "/" + level, Exam: exam, Stage: stage, Level: level, Duration: 600, Source: "Original demonstration mock; not PYQ", Kind: "original"}
	factor := map[string]int{"Easy": 1, "Medium": 2, "Hard": 3}[level]
	if factor == 0 {
		factor = 1
	}
	for i := 1; i <= 4; i++ {
		base := 100 * (i + factor)
		rate := 5 * (i + factor)
		ans := base * rate / 100
		p.Questions = append(p.Questions, Question{fmt.Sprintf("q%d", i), "Quantitative Aptitude", "Percentages", fmt.Sprintf("What is %d%% of %d?", rate, base), []string{fmt.Sprint(ans + 10), fmt.Sprint(ans), fmt.Sprint(ans + 5), fmt.Sprint(ans - 5)}, 1, fmt.Sprintf("Multiply %d by %d/100 = %d. Shortcut: divide the base by 100 first.", base, rate, ans)})
	}
	if factor >= 2 {
		for i := 1; i <= 2; i++ {
			cost := 1000 + 500*i
			markup := 20 + 10*i
			discount := 10
			selling := cost * (100 + markup) * (100 - discount) / 10000
			profit := selling - cost
			p.Questions = append(p.Questions, Question{fmt.Sprintf("pl%d", i), "Quantitative Aptitude", "Successive percentages", fmt.Sprintf("An item costs ₹%d, is marked up %d%% and discounted %d%%. Find the profit in rupees.", cost, markup, discount), []string{fmt.Sprint(profit + 50), fmt.Sprint(profit), fmt.Sprint(profit - 50), fmt.Sprint(profit + 100)}, 1, fmt.Sprintf("Selling price = %d × %d/100 × %d/100 = %d. Profit = selling price − cost price = %d.", cost, 100+markup, 100-discount, selling, profit)})
		}
	}
	if factor >= 3 {
		p.Questions = append(p.Questions, Question{"tw1", "Quantitative Aptitude", "Time and work", "A completes a task in 12 days and B in 18 days. How many days do they take together?", []string{"7.2", "15", "6", "9"}, 0, "Daily rates add: 1/12 + 1/18 = 5/36. Time = 36/5 = 7.2 days."})
	}
	for i := 1; i <= 4; i++ {
		step := factor + i
		start := i * 3
		v := start + 4*step
		p.Questions = append(p.Questions, Question{fmt.Sprintf("r%d", i), "Reasoning", "Arithmetic sequences", fmt.Sprintf("Find the next term: %d, %d, %d, %d, ?", start, start+step, start+2*step, start+3*step), []string{fmt.Sprint(v - 1), fmt.Sprint(v + step), fmt.Sprint(v), fmt.Sprint(v + 1)}, 2, fmt.Sprintf("The common difference is %d. Add it to the last term to get %d.", step, v)})
	}
	if !(stage == "Prelims" && (exam == "RRB Officer Scale I" || exam == "RRB Office Assistant")) {
		p.Questions = append(p.Questions, Question{"e1", "English", "Subject-verb agreement", "Choose the correct sentence.", []string{"Each of the books are new.", "Each of the books is new.", "Each books is new.", "Each of books are new."}, 1, "Each is singular; the verb agrees with each, not the plural noun in the of-phrase."}, Question{"e2", "English", "Articles", "Choose the correct article: She is ___ honest person.", []string{"a", "an", "the only", "no article"}, 1, "Use an before a vowel sound. Honest begins with a vowel sound because h is silent."})
	}
	if stage == "Mains" {
		p.Questions = append(p.Questions, Question{"g1", "Banking Awareness", "Banking fundamentals", "What does ATM stand for?", []string{"Automated Teller Machine", "Automatic Transfer Method", "Account Transaction Model", "Annual Tax Mechanism"}, 0, "ATM stands for Automated Teller Machine."}, Question{"g2", "Banking Awareness", "Banking fundamentals", "Which institution is India's central bank?", []string{"SBI", "SEBI", "RBI", "NABARD"}, 2, "The Reserve Bank of India is India's central bank."})
	}
	return p
}

// Practice produces original variants, not copies of the demonstration paper.
func Practice(concept string, seed int) []Question {
	out := []Question{}
	if seed < 0 {
		seed = 0
	}
	seed = seed % 10000
	for i := 0; i < 5; i++ {
		n := seed + i + 30
		var q Question
		switch concept {
		case "Percentages":
			base := 100 * (n + 2)
			rate := 5 + (n%16)*5
			v := base * rate / 100
			q = Question{fmt.Sprintf("p%d", i), "Quantitative Aptitude", concept, fmt.Sprintf("Calculate %d%% of %d.", rate, base), []string{fmt.Sprint(v - 5), fmt.Sprint(v + 10), fmt.Sprint(v), fmt.Sprint(v + 5)}, 2, fmt.Sprintf("%d × %d / 100 = %d.", base, rate, v)}
		case "Successive percentages":
			cost := 1000 + 1000*(n%10)
			markup := 20 + 10*(n%5)
			discount := 10
			sp := cost * (100 + markup) * (100 - discount) / 10000
			v := sp - cost
			q = Question{fmt.Sprintf("p%d", i), "Quantitative Aptitude", concept, fmt.Sprintf("A product costs ₹%d, is marked up %d%% then discounted %d%%. What is the profit in rupees?", cost, markup, discount), []string{fmt.Sprint(v + 10), fmt.Sprint(v), fmt.Sprint(v - 10), fmt.Sprint(v + 20)}, 1, fmt.Sprintf("Selling price = %d; subtract cost to obtain %d.", sp, v)}
		case "Time and work":
			days := 6 + n%20
			other := 2 * days
			v := float64(days) * 2 / 3
			q = Question{fmt.Sprintf("p%d", i), "Quantitative Aptitude", concept, fmt.Sprintf("A takes %d days and B takes %d days. Together, how many days? Round to two decimals.", days, other), []string{fmt.Sprintf("%.2f", v), fmt.Sprintf("%.2f", v+1), fmt.Sprintf("%.2f", v+2), fmt.Sprintf("%.2f", v+3)}, 0, "Add the work rates 1/A and 1/B; invert the sum."}
		case "Arithmetic sequences":
			step := n%17 + 2
			start := n * 3
			v := start + 4*step
			q = Question{fmt.Sprintf("p%d", i), "Reasoning", concept, fmt.Sprintf("Next term: %d, %d, %d, %d, ?", start, start+step, start+2*step, start+3*step), []string{fmt.Sprint(v), fmt.Sprint(v - 1), fmt.Sprint(v + 1), fmt.Sprint(v + step)}, 0, fmt.Sprintf("Add the common difference %d to the last term.", step)}
		default:
			return grammarPractice(concept)
		}
		out = append(out, q)
	}
	return out
}
func grammarPractice(concept string) []Question {
	switch concept {
	case "Subject-verb agreement":
		return []Question{
			{"p1", "English", concept, "Every one of the players ___ a kit.", []string{"have", "has", "having", "are having"}, 1, "Every one is singular; use has."},
			{"p2", "English", concept, "The list of names ___ on the desk.", []string{"are", "were", "is", "have"}, 2, "The head noun list is singular; the of-phrase does not change agreement."},
			{"p3", "English", concept, "Neither answer ___ correct.", []string{"are", "is", "be", "have"}, 1, "Neither modifies a singular noun here, so use is."},
		}
	case "Articles":
		return []Question{
			{"p1", "English", concept, "It took ___ hour.", []string{"a", "an", "the only", "no article"}, 1, "Hour begins with a vowel sound because h is silent."},
			{"p2", "English", concept, "She attends ___ university.", []string{"a", "an", "the only", "no article"}, 0, "University begins with a consonant /y/ sound."},
			{"p3", "English", concept, "He is ___ engineer.", []string{"a", "an", "no article", "some"}, 1, "Engineer begins with a vowel sound."},
		}
	case "Banking fundamentals":
		return []Question{
			{"p1", "Banking Awareness", concept, "What does NEFT stand for?", []string{"National Electronic Funds Transfer", "New Electronic Finance Tax", "National Exchange Fund Trust", "Net External Funds Transaction"}, 0, "NEFT stands for National Electronic Funds Transfer."},
			{"p2", "Banking Awareness", concept, "What does KYC stand for?", []string{"Keep Your Cash", "Know Your Customer", "Key Yield Capital", "Know Your Credit"}, 1, "KYC stands for Know Your Customer."},
		}
	}
	return []Question{}
}

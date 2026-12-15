package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type JobPreferences struct {
	Roles              []string `json:"roles"`
	IncludeMNC         bool     `json:"include_mnc"`
	IncludeInternships bool     `json:"include_internships"`
	MaxExperience      int      `json:"max_experience"`
	Locations          []string `json:"locations"`
	MinMonthlySalary   int      `json:"min_monthly_salary"`
}

func DefaultJobPreferences() JobPreferences {
	return JobPreferences{Roles: []string{}, Locations: []string{}, MaxExperience: 1}
}
func NormalizeJobPreferences(p JobPreferences) (JobPreferences, error) {
	if p.MaxExperience < 0 || p.MaxExperience > 40 || p.MinMonthlySalary < 0 || p.MinMonthlySalary > 10000000 || len(p.Roles) > 25 || len(p.Locations) > 15 {
		return p, errors.New("invalid preference limits")
	}
	clean := func(a []string) ([]string, error) {
		out := []string{}
		seen := map[string]bool{}
		for _, x := range a {
			x = strings.TrimSpace(x)
			if len([]rune(x)) > 80 {
				return nil, errors.New("preference too long")
			}
			k := strings.ToLower(x)
			if k != "" && !seen[k] {
				seen[k] = true
				out = append(out, x)
			}
		}
		return out, nil
	}
	var e error
	p.Roles, e = clean(p.Roles)
	if e != nil {
		return p, e
	}
	p.Locations, e = clean(p.Locations)
	return p, e
}
func LoadJobPreferences(ctx context.Context, db *sql.DB, userID int64) (JobPreferences, bool, error) {
	p := DefaultJobPreferences()
	var data []byte
	e := db.QueryRowContext(ctx, `SELECT preferences FROM career_job_preferences WHERE user_id=$1`, userID).Scan(&data)
	if errors.Is(e, sql.ErrNoRows) {
		return p, false, nil
	}
	if e != nil {
		return p, false, e
	}
	e = json.Unmarshal(data, &p)
	return p, true, e
}
func SaveJobPreferences(ctx context.Context, db *sql.DB, userID int64, p JobPreferences) error {
	p, e := NormalizeJobPreferences(p)
	if e != nil {
		return e
	}
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	_, e = db.ExecContext(ctx, `INSERT INTO career_job_preferences(user_id,preferences) VALUES($1,$2::jsonb) ON CONFLICT(user_id) DO UPDATE SET preferences=EXCLUDED.preferences,updated_at=NOW()`, userID, string(b))
	return e
}

type PersonalJob struct {
	CareerNotice
	Company           string     `json:"company"`
	Category          string     `json:"category"`
	FirstSeen         *time.Time `json:"first_seen_at"`
	MinimumExperience *int       `json:"minimum_experience"`
	MonthlySalary     *int       `json:"monthly_salary"`
	MatchStatus       string     `json:"match_status"`
	Reason            string     `json:"reason"`
	Score             int        `json:"score"`
}

var expYears = regexp.MustCompile(`(?i)\b([0-9]{1,2})\s*(?:(?:-|–|—|to)\s*[0-9]{1,2}\s*)?\+?\s*(?:years?|yrs?)\b`)
var expMonths = regexp.MustCompile(`(?i)\b([0-9]{1,3})\s*(?:(?:-|–|—|to)\s*[0-9]{1,3}\s*)?\+?\s*months?\s+(?:of\s+)?(?:work\s+|relevant\s+|professional\s+)?experience\b`)
var expFresh = regexp.MustCompile(`(?i)\b(freshers?|new grads?|new graduates?|graduate trainees?|no (?:prior )?experience required|entry[- ]level)\b`)
var expSenior = regexp.MustCompile(`(?i)\b(senior|sr\.?|principal|staff engineer|lead|director|head of|vice president|architect|manager)\b`)
var monthlyPay = regexp.MustCompile(`(?i)(?:₹|INR\s*|Rs\.?\s*)([0-9][0-9,]{3,8})\s*(?:(?:-|–|to)\s*(?:₹|INR\s*|Rs\.?\s*)?[0-9][0-9,]{3,8}\s*)?(?:/\s*month|per\s+month|monthly)\b`)

// Conservative heuristic: only classify explicit evidence; conflicting numbers use
// the largest lower bound. Generic text and salary are not inferred.
func experienceEvidence(title, details string) *int {
	// Count explicit experience evidence, not arbitrary company age or contract duration.
	text := title
	for _, chunk := range strings.FieldsFunc(details, func(r rune) bool { return r == '|' || r == ';' || r == '\n' }) {
		lower := strings.ToLower(chunk)
		if strings.Contains(lower, "experience") || strings.Contains(lower, "years in") || strings.Contains(lower, "years with") || strings.Contains(lower, "years of") || strings.Contains(lower, "yrs of") || strings.Contains(lower, "exp:") {
			text += " | " + chunk
		}
	}
	max := -1
	for _, m := range expYears.FindAllStringSubmatch(text, -1) {
		v, _ := strconv.Atoi(m[1])
		if v > max {
			max = v
		}
	}
	for _, m := range expMonths.FindAllStringSubmatch(text, -1) {
		v, _ := strconv.Atoi(m[1])
		v = (v + 11) / 12
		if v > max {
			max = v
		}
	}
	if max < 0 && expFresh.MatchString(title+" "+details) {
		max = 0
	}
	if max < 0 {
		return nil
	}
	return &max
}
func salaryEvidence(text string) *int {
	m := monthlyPay.FindStringSubmatch(text)
	if len(m) == 0 {
		return nil
	}
	v, e := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	if e != nil || v <= 0 {
		return nil
	}
	return &v
}

var roleAliases = map[string][]string{
	"ai engineer":       {"ai engineer", "artificial intelligence engineer", "applied ai engineer", "machine learning engineer"},
	"genai engineer":    {"genai engineer", "gen ai engineer", "generative ai engineer", "generative ai developer", "genai developer", "gen ai developer"},
	"llm engineer":      {"llm engineer", "large language model engineer", "llm developer", "rag engineer"},
	"backend developer": {"backend developer", "backend engineer", "back end developer", "back end engineer", "backend software engineer", "server side developer"},
	"java developer":    {"java developer", "java engineer", "java backend developer", "java software engineer", "java backend engineer"},
	"go developer":      {"go developer", "golang developer", "go engineer", "golang engineer", "go backend developer", "golang backend engineer", "backend engineer golang"},
}
var wordClean = regexp.MustCompile(`[^a-z0-9]+`)

func normalizeWords(s string) string {
	return strings.TrimSpace(wordClean.ReplaceAllString(strings.ToLower(s), " "))
}
func phraseMatch(text, phrase string) bool {
	p := normalizeWords(phrase)
	return p != "" && strings.Contains(" "+normalizeWords(text)+" ", " "+p+" ")
}
func preferredRole(title string, roles []string) bool {
	for _, r := range roles {
		if phraseMatch(title, r) {
			return true
		}
		for _, a := range roleAliases[normalizeWords(r)] {
			if phraseMatch(title, a) {
				return true
			}
		}
	}
	return false
}
func topMNC(id string) bool {
	switch id {
	case "deloitte-direct", "cognizant-direct", "infosys-direct", "wipro-direct", "accenture-direct", "capgemini-direct", "tcs-direct":
		return true
	}
	return false
}
func matchPersonalJob(n CareerNotice, s CareerSource, p JobPreferences, first *time.Time) (PersonalJob, bool) {
	j := PersonalJob{CareerNotice: n, Company: s.Name, Category: s.Category, FirstSeen: first}
	switch s.Category {
	case "MNC Jobs", "Software / IT", "Private Jobs", "Non-IT / Core", "Internships", "Government Jobs", "Apprenticeships", "Overseas Jobs":
	default:
		return j, false
	}
	// Legacy Firecrawl company-directory hits must not be treated as job details.
	if legacyDirectSource(s.ID) && s.Category == "Software / IT" {
		return j, false
	}
	if !p.IncludeInternships && (s.Category == "Internships" || internTitle.MatchString(n.Title)) {
		return j, false
	}
	role := preferredRole(n.Title, p.Roles)
	mnc := p.IncludeMNC && topMNC(s.ID)
	if !role && !mnc {
		return j, false
	}
	if publicBoardJobURL(n.URL, s) == "" || (topMNC(s.ID) && !expandedRelevant("MNC Jobs", n.Title, n.URL)) {
		return j, false
	}
	if p.MaxExperience <= 1 && expSenior.MatchString(n.Title) {
		return j, false
	}
	j.MinimumExperience = experienceEvidence(n.Title, n.Eligibility+" | "+n.Description)
	if j.MinimumExperience != nil && *j.MinimumExperience > p.MaxExperience {
		return j, false
	}
	j.MonthlySalary = salaryEvidence(n.Description + " " + n.Eligibility)
	j.MatchStatus = "matched"
	j.Reason = "Role or MNC preference matches; verify eligibility on the official page."
	j.Score = 40
	if role {
		j.Score += 20
	}
	if mnc {
		j.Score += 15
	}
	if j.MinimumExperience == nil {
		j.MatchStatus = "review"
		j.Reason = "Experience not confirmed; verify the official listing."
	} else {
		j.Score += 20
	}
	if len(p.Locations) > 0 {
		found := false
		for _, loc := range p.Locations {
			if strings.EqualFold(loc, "Anywhere") || phraseMatch(n.Title+" "+n.Description, loc) {
				found = true
				break
			}
		}
		if !found {
			j.MatchStatus = "review"
			j.Reason += " Preferred location not confirmed."
		} else {
			j.Score += 5
		}
	}
	if p.MinMonthlySalary > 0 {
		if j.MonthlySalary != nil && *j.MonthlySalary < p.MinMonthlySalary {
			return j, false
		}
		if j.MonthlySalary != nil {
			j.Score += 5
		} else {
			j.Reason += " Salary not captured."
		}
	}
	if first != nil && time.Since(*first) < 48*time.Hour {
		j.Score += 5
	}
	return j, true
}
func ListPersonalJobs(ctx context.Context, db *sql.DB, p JobPreferences) ([]PersonalJob, error) {
	out := []PersonalJob{}
	if len(p.Roles) == 0 && !p.IncludeMNC {
		return out, nil
	}
	sources := map[string]CareerSource{}
	for _, s := range CareerSources() {
		sources[s.ID] = s
	}
	rows, e := db.QueryContext(ctx, `SELECT n.url,n.source_id,n.title,n.description,n.eligibility,n.deadline,n.how_to_apply,n.checked_at,n.first_seen_at,(COALESCE(d.details,'{}'::jsonb)-'ai_source_text'-'v6_evidence'),COALESCE(d.status,'') FROM career_hub_notices n LEFT JOIN career_notice_details_v5 d ON d.url=n.url WHERE n.checked_at > NOW()-INTERVAL '14 days' ORDER BY n.checked_at DESC LIMIT 5000`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var n CareerNotice
		var first sql.NullTime
		var raw []byte
		if e = rows.Scan(&n.URL, &n.SourceID, &n.Title, &n.Description, &n.Eligibility, &n.Deadline, &n.HowToApply, &n.CheckedAt, &first, &raw, &n.DetailStatus); e != nil {
			return nil, e
		}
		attachCareerDetails(&n, first, raw)
		if n.Details != nil && n.Details.End != "" && n.Details.End < time.Now().Add(330*time.Minute).Format("2006-01-02") {
			continue
		}
		s, ok := sources[n.SourceID]
		if !ok {
			continue
		}
		var f *time.Time
		if first.Valid {
			v := first.Time
			f = &v
		}
		if j, ok := matchPersonalJob(n, s, p, f); ok {
			out = append(out, j)
		}
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].MatchStatus != out[j].MatchStatus {
			return out[i].MatchStatus == "matched"
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].CheckedAt.After(out[j].CheckedAt)
	})
	if len(out) > 200 {
		out = out[:200]
	}
	return out, nil
}

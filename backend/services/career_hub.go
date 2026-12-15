package services

import (
	"ai-classroom/backend/monitoring"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Source entries are directories, not assertions of open jobs or eligibility.
type CareerSource struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Category    string   `json:"category"`
	Levels      []string `json:"levels"`
	Country     string   `json:"country"`
	Description string   `json:"description"`
	Domain      string   `json:"-"`
	Query       string   `json:"-"`
}

var schoolLevels = []string{"Primary (1–5)", "Middle (6–8)", "Secondary (9–10)", "Intermediate (11–12)"}
var higherLevels = []string{"ITI", "Diploma", "B.Tech / B.E.", "Degree", "MBA", "MCA", "M.Tech / M.Sc", "PhD"}
var allLevels = append(append([]string{}, schoolLevels...), higherLevels...)

func careerSource(id, name, link, category, country, domain, query, description string, levels []string) CareerSource {
	return CareerSource{ID: id, Name: name, URL: link, Category: category, Levels: levels, Country: country, Description: description, Domain: domain, Query: query}
}
func CareerSources() []CareerSource {
	return append([]CareerSource{
		careerSource("mongodb", "MongoDB Careers", "https://www.mongodb.com/careers", "Software / IT", "India", "mongodb.com", "MongoDB careers India", "Official MongoDB job listings through Greenhouse public API.", higherLevels),

		careerSource("nsp", "National Scholarship Portal", "https://scholarships.gov.in/", "Scholarships", "India", "scholarships.gov.in", "scholarship application notification eligibility", "Central and state scholarship schemes; check scheme-specific class, income, marks and dates.", allLevels),
		careerSource("nmmss", "Ministry of Education – NMMSS", "https://www.education.gov.in/", "Scholarships", "India", "education.gov.in", "National Means cum Merit Scholarship scheme notification", "School scholarship information; verify the current scheme and state selection requirements.", schoolLevels),
		careerSource("aicte", "AICTE Internships", "https://internship.aicte-india.org/", "Internships", "India", "internship.aicte-india.org", "internship application eligibility", "Internships and training listings; verify each employer's requirements.", higherLevels),
		careerSource("nats", "National Apprenticeship Training Scheme", "https://nats.education.gov.in/", "Apprenticeships", "India", "nats.education.gov.in", "graduate diploma apprenticeship notification", "Graduate and technician apprenticeships; check discipline, pass-out year and eligibility.", higherLevels),
		careerSource("naps", "Apprenticeship India", "https://www.apprenticeshipindia.gov.in/", "Apprenticeships", "India", "apprenticeshipindia.gov.in", "apprenticeship opportunity notification", "Trade and establishment apprenticeship opportunities.", []string{"Secondary (9–10)", "Intermediate (11–12)", "ITI", "Diploma", "Degree", "B.Tech / B.E."}),
		careerSource("ncs", "National Career Service", "https://www.ncs.gov.in/", "Private Jobs", "India", "ncs.gov.in", "recruitment job fair vacancy", "Official career services, employment listings and job fairs. Do not pay unverified recruiters.", higherLevels),
		careerSource("tcs", "TCS Careers", "https://www.tcs.com/careers", "Software / IT", "India", "tcs.com", "careers hiring graduate experienced job India", "Employer career portal; check fresher and experienced hiring details.", []string{"B.Tech / B.E.", "Degree", "MBA", "MCA", "M.Tech / M.Sc"}),
		careerSource("infosys", "Infosys Careers", "https://www.infosys.com/careers/", "Software / IT", "India", "infosys.com", "careers graduate hiring India job", "Official software and consulting careers portal.", higherLevels),
		careerSource("wipro", "Wipro Careers", "https://careers.wipro.com/", "Software / IT", "International", "careers.wipro.com", "jobs software engineering graduate careers", "Official employer job search.", higherLevels),
		careerSource("tata", "Tata Careers", "https://www.tata.com/careers", "Non-IT / Core", "India", "tata.com", "careers manufacturing engineering jobs", "Group careers: manufacturing, engineering, operations and business roles.", higherLevels),
		careerSource("lnt", "Larsen & Toubro Careers", "https://www.larsentoubro.com/corporate/careers/", "Non-IT / Core", "India", "larsentoubro.com", "careers engineering hiring recruitment", "Engineering, infrastructure, manufacturing and related roles.", higherLevels),
		careerSource("upsc", "Union Public Service Commission", "https://upsc.gov.in/", "Government Jobs", "India", "upsc.gov.in", "recruitment advertisement examination notification", "Central examinations and recruitment notices; read the official notification.", higherLevels),
		careerSource("ssc", "Staff Selection Commission", "https://ssc.gov.in/", "Government Jobs", "India", "ssc.gov.in", "notice recruitment examination application", "Central government examinations and notices.", append([]string{"Secondary (9–10)", "Intermediate (11–12)"}, higherLevels...)),
		careerSource("rrb", "Railway Recruitment Boards", "https://www.rrbcdg.gov.in/", "Government Jobs", "India", "rrbcdg.gov.in", "centralised employment notice recruitment", "Railway recruitment notices; read the official RRB notification.", append([]string{"Secondary (9–10)", "Intermediate (11–12)"}, higherLevels...)),
		careerSource("ibps", "Institute of Banking Personnel Selection", "https://www.ibps.in/", "Government Jobs", "India", "ibps.in", "recruitment notification application banking", "Participating bank recruitment and selection notices.", higherLevels),
		careerSource("apsc", "Andhra Pradesh Public Service Commission", "https://psc.ap.gov.in/", "Government Jobs", "India", "psc.ap.gov.in", "recruitment notification eligibility", "Andhra Pradesh state recruitment notices.", higherLevels),
		careerSource("tgpsc", "Telangana Public Service Commission", "https://www.tspsc.gov.in/", "Government Jobs", "India", "tspsc.gov.in", "recruitment notification eligibility", "Telangana state recruitment notices; follow the commission's official redirects if applicable.", higherLevels),
		careerSource("isro", "ISRO Careers", "https://www.isro.gov.in/Careers.html", "Government Jobs", "India", "isro.gov.in", "career recruitment advertisement apprentice scientist", "Space sector recruitment and apprenticeships.", higherLevels),
		careerSource("swayam", "SWAYAM", "https://swayam.gov.in/", "Free Education", "India", "swayam.gov.in", "online courses enrollment", "Online learning; verify course access and any certification fees.", allLevels),
		careerSource("diksha", "DIKSHA", "https://diksha.gov.in/", "Free Education", "India", "diksha.gov.in", "school learning resources", "School learning resources and teacher materials.", schoolLevels),
		careerSource("skillindia", "Skill India Digital", "https://www.skillindiadigital.gov.in/", "Free Education", "India", "skillindiadigital.gov.in", "training course skill development", "Skills and training directory; verify charges and eligibility.", allLevels),
		careerSource("daad", "DAAD Scholarship Database", "https://www.daad.de/en/", "Study Abroad", "Germany", "daad.de", "scholarship application international students funding", "German academic funding and study guidance; verify programme requirements.", higherLevels),
		careerSource("chevening", "Chevening Scholarships", "https://www.chevening.org/", "Study Abroad", "UK", "chevening.org", "scholarship eligibility application deadline", "UK scholarship information; consult current eligibility and application guidance.", higherLevels),
		careerSource("educationusa", "EducationUSA", "https://educationusa.state.gov/", "Study Abroad", "USA", "educationusa.state.gov", "international students funding admissions", "Official US higher education guidance and funding information.", higherLevels),
		careerSource("studyau", "Study Australia", "https://www.studyaustralia.gov.au/", "Study Abroad", "Australia", "studyaustralia.gov.au", "scholarships international students admission", "Official study and scholarship guidance.", higherLevels),
		careerSource("educanada", "EduCanada", "https://www.educanada.ca/", "Study Abroad", "Canada", "educanada.ca", "scholarships international students", "Official Canadian study and scholarship guidance.", higherLevels),
		careerSource("erasmus", "Erasmus+", "https://erasmus-plus.ec.europa.eu/", "Study Abroad", "International", "erasmus-plus.ec.europa.eu", "Erasmus Mundus scholarship application", "European education and mobility programmes.", higherLevels),
		careerSource("makegermany", "Make it in Germany", "https://www.make-it-in-germany.com/en/", "Overseas Jobs", "Germany", "make-it-in-germany.com", "job listings skilled workers visa", "Official skilled-worker employment and immigration guidance.", higherLevels),
		careerSource("eures", "EURES", "https://eures.europa.eu/", "Overseas Jobs", "International", "eures.europa.eu", "job opportunities living working Europe", "European employment network; work authorization varies by country.", higherLevels),
		careerSource("emigrate", "eMigrate", "https://emigrate.gov.in/", "Overseas Jobs", "International", "emigrate.gov.in", "overseas employment recruiting agents advisory", "Indian government overseas employment guidance; verify recruiters and visa procedures.", higherLevels),
		careerSource("ukwork", "GOV.UK – Work visas", "https://www.gov.uk/browse/visas-immigration/work-visas", "Overseas Jobs", "UK", "gov.uk", "skilled worker visa eligibility sponsorship", "Official work visa guidance; not a job listing.", higherLevels),
		careerSource("uae", "UAE Government Portal", "https://u.ae/en/", "Overseas Jobs", "UAE", "u.ae", "working in UAE employment visa official", "Official employment and residency information; not a job listing.", higherLevels),
		careerSource("sg", "Singapore Ministry of Manpower", "https://www.mom.gov.sg/", "Overseas Jobs", "Singapore", "mom.gov.sg", "employment pass eligibility work permit", "Official work pass guidance; not a job listing.", higherLevels),
	}, hybridDirectory()...)
}

type CareerNotice struct {
	Details      *CareerDetailsV5 `json:"details,omitempty"`
	DetailStatus string           `json:"detail_status,omitempty"`
	FirstSeenAt  *time.Time       `json:"first_seen_at,omitempty"`
	URL          string           `json:"url"`
	SourceID     string           `json:"source_id"`
	Title        string           `json:"title"`
	Description  string           `json:"description"`
	Eligibility  string           `json:"eligibility"`
	Deadline     string           `json:"deadline"`
	HowToApply   string           `json:"how_to_apply"`
	CheckedAt    time.Time        `json:"checked_at"`
}

func careerClip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}
func CareerOfficialURL(raw, domain string) string {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.Port() != "" {
		return ""
	}
	h := strings.ToLower(u.Hostname())
	if h != domain && !strings.HasSuffix(h, "."+domain) {
		return ""
	}
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(strings.ToLower(k), "utm_") || k == "gclid" || k == "fbclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return careerClip(u.String(), 2000)
}

// Extract only explicit labelled text, never invent deadlines or eligibility.
func careerField(md string, labels ...string) string {
	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSpace(strings.Trim(line, "#* -\t"))
		line = strings.ReplaceAll(line, "**", "")
		for _, label := range labels {
			prefix := strings.ToLower(label) + ":"
			if strings.HasPrefix(strings.ToLower(line), prefix) {
				v := strings.TrimSpace(line[len(prefix):])
				if v != "" {
					return careerClip(v, 500)
				}
			}
		}
	}
	return ""
}

type careerHit struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Markdown    string `json:"markdown"`
}

func CareerNoticeFromHit(s CareerSource, h careerHit, now time.Time) (CareerNotice, bool) {
	link := CareerOfficialURL(h.URL, s.Domain)
	title := careerClip(h.Title, 240)
	if link == "" || title == "" || (strings.HasPrefix(s.ID, "intern-") && !internshipPosting(title, link)) {
		return CareerNotice{}, false
	}
	details := careerDetailsFromText(h.Markdown)

	return CareerNotice{Details: &details, URL: link, SourceID: s.ID, Title: title, Description: careerClip(h.Description, 700), Eligibility: careerField(h.Markdown, "eligibility", "qualification", "educational qualification"), Deadline: careerField(h.Markdown, "last date", "application deadline", "closing date"), HowToApply: careerField(h.Markdown, "how to apply", "application process"), CheckedAt: now.UTC()}, true
}

type CareerCollector struct {
	DB       *sql.DB
	Key      string
	Daily    int
	Scrape   bool
	Client   *http.Client
	Endpoint string
	Now      func() time.Time
}

func NewCareerCollector(db *sql.DB) *CareerCollector {
	n, _ := strconv.Atoi(os.Getenv("CAREER_FIRECRAWL_SEARCHES_PER_DAY"))
	if n < 1 || n > 3 {
		n = 1
	}
	return &CareerCollector{DB: db, Key: strings.TrimSpace(os.Getenv("FIRECRAWL_API_KEY")), Daily: n, Scrape: os.Getenv("CAREER_FIRECRAWL_SCRAPE") == "true", Client: &http.Client{
		Transport: monitoring.TracedTransport("Firecrawl.Search"), Timeout: 70 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, Endpoint: "https://api.firecrawl.dev/v2/search", Now: time.Now}
}
func (c *CareerCollector) Search(ctx context.Context, s CareerSource) ([]CareerNotice, error) {
	ctx, span := monitoring.StartSpan(ctx, "Career.FirecrawlSearch")
	defer span.End()

	if c.Key == "" {
		return nil, errors.New("Firecrawl key missing")
	}
	payload := map[string]any{"query": s.Query + " site:" + s.Domain, "limit": 5, "sources": []map[string]string{{"type": "web"}}, "includeDomains": []string{s.Domain}, "safe": true, "timeout": 60000}
	if c.Scrape {
		payload["scrapeOptions"] = map[string]any{"formats": []string{"markdown"}, "onlyMainContent": true}
	}
	b, e := json.Marshal(payload)
	if e != nil {
		return nil, e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", c.Endpoint, bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	res, e := c.Client.Do(req)
	if e != nil {
		return nil, errors.New("Firecrawl request unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Firecrawl HTTP %d", res.StatusCode)
	}
	var out struct {
		Success bool `json:"success"`
		Data    struct {
			Web []careerHit `json:"web"`
		} `json:"data"`
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&out); e != nil || !out.Success {
		return nil, errors.New("invalid Firecrawl response")
	}
	items := []CareerNotice{}
	seen := map[string]bool{}
	for _, h := range out.Data.Web {
		if n, ok := CareerNoticeFromHit(s, h, c.Now()); ok && !seen[n.URL] && careerV5DiscoveryAccept(s, n) {
			seen[n.URL] = true
			items = append(items, n)
		}
	}
	return items, nil
}
func (c *CareerCollector) RunOnce(ctx context.Context) error {
	ctx, span := monitoring.StartSpan(ctx, "Career.FirecrawlCollection")
	defer span.End()

	if c.Key == "" {
		return nil
	}
	now := c.Now().UTC()
	day := now.Format("2006-01-02")
	sources := make([]CareerSource, 0)
	for _, source := range CareerSources() {
		if !firecrawlDiscoveryEligible(source) {
			continue
		}
		sources = append(sources, source)
	}

	if len(sources) == 0 {
		return nil
	}
	for slot := 0; slot < c.Daily; slot++ {
		// Reserve before external call; DB uniqueness prevents duplicate spending across restarts.
		result, e := c.DB.ExecContext(ctx, `INSERT INTO career_hub_scan_days(day,slot) VALUES($1,$2) ON CONFLICT DO NOTHING`, day, slot)
		if e != nil {
			return e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			continue
		}
		s := chooseCareerDiscovery(sources, int(now.Unix()/86400), c.Daily, slot)
		if (int(now.Unix()/86400)+slot)%3 == 0 {
			if fallback, ok := careerFallbackSource(ctx, c.DB, now, slot); ok {
				s = fallback
			}
		}
		items, e := c.Search(ctx, s)
		if e != nil {
			return e
		}
		for _, n := range items {
			_, e = c.DB.ExecContext(ctx, `INSERT INTO career_hub_notices(url,source_id,title,description,eligibility,deadline,how_to_apply,checked_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(url) DO UPDATE SET source_id=EXCLUDED.source_id,title=EXCLUDED.title,description=EXCLUDED.description,eligibility=EXCLUDED.eligibility,deadline=EXCLUDED.deadline,how_to_apply=EXCLUDED.how_to_apply,checked_at=EXCLUDED.checked_at`, n.URL, n.SourceID, n.Title, n.Description, n.Eligibility, n.Deadline, n.HowToApply, n.CheckedAt)
			if e != nil {
				return e
			}

			if n.Details != nil && n.Details.Description != "" {
				raw, err := json.Marshal(n.Details)
				if err != nil {
					return err
				}

				_, e = c.DB.ExecContext(ctx, `
                    INSERT INTO career_notice_details_v5
                    (url, details, status, checked_at)
                    VALUES ($1, $2::jsonb, 'collected', NOW())
                    ON CONFLICT(url) DO UPDATE SET
                    details = career_notice_details_v5.details ||
                    COALESCE(
                        (SELECT jsonb_object_agg(key, value)
                         FROM jsonb_each(EXCLUDED.details)
                         WHERE value <> '""'::jsonb
                           AND value <> 'null'::jsonb),
                        '{}'::jsonb
                    ),
                    status = 'collected'
                `, n.URL, string(raw))

				if e != nil {
					return e
				}
			}
		}
		log.Printf("Career Hub: source=%s notices=%d", s.ID, len(items))
	}
	_, e := c.DB.ExecContext(ctx, `DELETE FROM career_hub_notices WHERE checked_at < NOW()-INTERVAL '30 days'`)
	return e
}
func StartCareerCollector(db *sql.DB) {
	if os.Getenv("CAREER_FIRECRAWL_ENABLED") != "true" {
		return
	}
	c := NewCareerCollector(db)
	if c.Key == "" {
		log.Print("Career Hub: Firecrawl disabled (key missing)")
		return
	}
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			if e := c.RunOnce(ctx); e != nil {
				log.Printf("Career Hub collection failed: %v", e)
			}
			cancel()
			<-ticker.C
		}
	}()
}
func ListCareerNotices(ctx context.Context, db *sql.DB) ([]CareerNotice, error) {
	ctx, span := monitoring.StartSpan(ctx, "Career.ListNotices")
	defer span.End()

	rows, e := db.QueryContext(ctx, `SELECT n.url,n.source_id,n.title,n.description,n.eligibility,n.deadline,n.how_to_apply,n.checked_at,n.first_seen_at,(COALESCE(d.details,'{}'::jsonb)-'ai_source_text'-'v6_evidence'),COALESCE(d.status,'') FROM career_hub_notices n LEFT JOIN career_notice_details_v5 d ON d.url=n.url WHERE n.checked_at > NOW()-INTERVAL '14 days' ORDER BY n.first_seen_at DESC NULLS LAST,n.checked_at DESC LIMIT 5000`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []CareerNotice{}
	for rows.Next() {
		var n CareerNotice
		var first sql.NullTime
		var raw []byte
		if e = rows.Scan(&n.URL, &n.SourceID, &n.Title, &n.Description, &n.Eligibility, &n.Deadline, &n.HowToApply, &n.CheckedAt, &first, &raw, &n.DetailStatus); e != nil {
			return nil, e
		}
		attachCareerDetails(&n, first, raw)
		out = append(out, n)
	}
	return out, rows.Err()
}

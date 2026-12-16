package services

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Details are source excerpts, not generated claims. An empty field means unknown.
type CareerDetailsV5 struct {
	SourceText    string `json:"ai_source_text,omitempty"`
	Start         string `json:"application_start"`
	End           string `json:"application_end"`
	Posted        string `json:"posted_at"`
	Qualification string `json:"qualification"`
	Experience    string `json:"experience"`
	Salary        string `json:"salary"`
	Location      string `json:"location"`
	Vacancies     string `json:"vacancies"`
	Age           string `json:"age_limit"`
	Fee           string `json:"fee"`
	Duration      string `json:"duration"`
	PDF           string `json:"pdf_url"`
	Apply         string `json:"apply_url"`
	Description   string `json:"detail_excerpt"`
}

var detailDate = regexp.MustCompile(`(?i)\b(?:\d{4}-\d{2}-\d{2}|\d{1,2}[./-]\d{1,2}[./-]\d{4}|\d{1,2}\s+[a-z]{3,9}\s+\d{4}|[a-z]{3,9}\s+\d{1,2},?\s+\d{4})\b`)

func normalizeCareerDate(v string) string {
	for _, f := range []string{"2006-01-02", "2/1/2006", "2-1-2006", "2.1.2006", "2 Jan 2006", "2 January 2006", "Jan 2, 2006", "January 2, 2006", "Jan 2 2006", "January 2 2006"} {
		if t, e := time.Parse(f, strings.TrimSpace(v)); e == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}
func detailField(text string, labels ...string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		for _, label := range labels {
			if strings.HasPrefix(strings.ToLower(line), label) && (len(line) == len(label) || strings.ContainsRune(" :\t–-", rune(line[len(label)]))) {
				rest := strings.TrimSpace(strings.TrimLeft(line[len(label):], " :\t–-"))
				if rest != "" {
					return careerClip(rest, 500)
				}
			}
		}
	}
	return ""
}
func dateField(text string, labels ...string) string {
	return normalizeCareerDate(detailDate.FindString(detailField(text, labels...)))
}

func normalizeCareerDetailText(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.ReplaceAll(line, "**", "")
		line = strings.TrimLeft(line, "#* ")

		if strings.HasPrefix(line, "|") {
			cells := strings.Split(strings.Trim(line, "|"), "|")
			if len(cells) == 2 {
				line = strings.TrimSpace(cells[0]) + ": " +
					strings.TrimSpace(cells[1])
			}
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

var careerOpeningPattern = regexp.MustCompile(
	`(?i)\b(?:date of opening|application start date|opening date|commencement of online application)\s*[:–—-]?\s*(` + detailDate.String() + `)`,
)

var careerClosingPattern = regexp.MustCompile(
	`(?i)\b(?:last date for online application|application deadline|last date to apply|closing date|date of closing)\s*[:–—-]?\s*(` + detailDate.String() + `)`,
)

func careerInlineDates(text string, d *CareerDetailsV5) {
	if d.Start == "" {
		if m := careerOpeningPattern.FindStringSubmatch(text); len(m) > 1 {
			d.Start = normalizeCareerDate(m[1])
		}
	}

	if d.End == "" {
		if m := careerClosingPattern.FindStringSubmatch(text); len(m) > 1 {
			d.End = normalizeCareerDate(m[1])
		}
	}
}

func careerDateFallback(text string, d *CareerDetailsV5) {
	careerInlineDates(text, d)
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(line)

		if strings.Contains(lower, "examination") ||
			strings.Contains(lower, "interview date") ||
			strings.Contains(lower, "admit card") {
			continue
		}

		dates := detailDate.FindAllString(line, -1)

		if len(dates) == 1 {
			date := normalizeCareerDate(dates[0])

			if d.Start == "" &&
				(strings.HasPrefix(lower, "applications open on ") ||
					strings.HasPrefix(lower, "application starts on ") ||
					strings.HasPrefix(lower, "applications open from ")) {
				d.Start = date
			}

			if d.End == "" &&
				(strings.HasPrefix(lower, "apply before ") ||
					strings.HasPrefix(lower, "apply by ") ||
					strings.HasPrefix(lower, "last date:") ||
					strings.HasPrefix(lower, "applications close on ") ||
					strings.HasPrefix(lower, "registration deadline:")) {
				d.End = date
			}
		}

		if len(dates) == 2 &&
			(strings.HasPrefix(lower, "registration:") ||
				strings.HasPrefix(lower, "application period:") ||
				strings.HasPrefix(lower, "applications accepted from ") ||
				strings.HasPrefix(lower, "applications open from ")) &&
			strings.Contains(lower, " to ") {

			start := normalizeCareerDate(dates[0])
			end := normalizeCareerDate(dates[1])

			if start != "" && end != "" && start <= end {
				if d.Start == "" {
					d.Start = start
				}
				if d.End == "" {
					d.End = end
				}
			}
		}
	}
}

func careerDetailsFromText(text string) CareerDetailsV5 {
	text = normalizeCareerDetailText(v74Clean(text))
	d := CareerDetailsV5{Start: dateField(text, "application start date", "start date of application", "opening date", "online registration starts", "commencement of online application", "starting date for online application"), End: dateField(text, "application deadline", "application last date", "last date for online application", "last date for submission", "last date to apply", "last date of application", "closing date"), Posted: dateField(text, "date posted", "posted date", "posting date"), Qualification: detailField(text, "educational qualification", "minimum qualification", "qualification", "education requirements"), Experience: detailField(text, "required experience", "minimum experience", "work experience", "experience"), Salary: detailField(text, "salary", "stipend", "pay scale", "remuneration", "monthly pay", "compensation"), Location: detailField(text, "job location", "location", "place of posting"), Vacancies: detailField(text, "total vacancies", "number of vacancies", "vacancies"), Age: detailField(text, "age limit", "maximum age"), Fee: detailField(text, "application fee", "examination fee"), Duration: detailField(text, "internship duration", "duration"), Description: careerClip(strings.Join(strings.Fields(text), " "), 2500)}
	careerDateFallback(text, &d)
	careerExtraFieldsV52(text, &d)
	v74Fields(text, &d)
	d.SourceText = careerV6Source(text)
	careerV6ApplyRules(text, &d)
	v74CleanDetails(&d)
	return d
}

var detailScript = regexp.MustCompile(`(?is)<script\b[^>]*type\s*=\s*["']application/ld\+json["'][^>]*>(.*?)</script\s*>`)

func careerJobPosting(v any) map[string]any {
	switch x := v.(type) {
	case map[string]any:
		if detailString(x["@type"]) == "JobPosting" {
			return x
		}
		if g, ok := x["@graph"]; ok {
			return careerJobPosting(g)
		}
	case []any:
		for _, i := range x {
			if j := careerJobPosting(i); j != nil {
				return j
			}
		}
	}
	return nil
}
func detailString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
func pdfPath(link string) bool {
	u, e := url.Parse(link)
	return e == nil && strings.HasSuffix(strings.ToLower(u.Path), ".pdf")
}

var careerNoiseBlocks = regexp.MustCompile(
	`(?is)<(?:header|footer|nav|aside|noscript|iframe|svg)\b[^>]*>.*?</(?:header|footer|nav|aside|noscript|iframe|svg)\s*>`,
)

var careerMainBlock = regexp.MustCompile(
	`(?is)<main\b[^>]*>(.*?)</main\s*>`,
)

func careerCleanHTML(raw string) string {
	raw = jobHidden.ReplaceAllString(raw, " ")
	raw = careerNoiseBlocks.ReplaceAllString(raw, " ")

	if m := careerMainBlock.FindStringSubmatch(raw); len(m) == 2 {
		if len(strings.TrimSpace(hybridText(m[1]))) > 300 {
			raw = m[1]
		}
	}

	return raw
}

func careerDetailsFromHTML(raw, link, domain string) CareerDetailsV5 {
	d := careerDetailsFromText(v74Clean(careerCleanHTML(raw)))
	for _, m := range detailScript.FindAllStringSubmatch(raw, -1) {
		var v any
		if json.Unmarshal([]byte(m[1]), &v) != nil {
			continue
		}
		j := careerJobPosting(v)
		if j == nil {
			continue
		}
		careerStructuredFieldsV52(j, &d)
		if s := detailString(j["datePosted"]); len(s) >= 10 {
			d.Posted = normalizeCareerDate(s[:10])
		}
		if s := detailString(j["validThrough"]); len(s) >= 10 {
			d.End = normalizeCareerDate(s[:10])
		}
		if s := detailString(j["description"]); s != "" {
			d.Description = careerClip(hybridText(s), 2500)
			d.SourceText = careerV6Source(hybridText(s) + " " + d.SourceText)
		}
		if s := detailString(j["qualifications"]); s != "" {
			d.Qualification = careerClip(hybridText(s), 500)
		}
		if s := detailString(j["experienceRequirements"]); s != "" {
			d.Experience = careerClip(hybridText(s), 500)
		}
		if s := detailString(j["educationRequirements"]); s != "" && d.Qualification == "" {
			d.Qualification = careerClip(hybridText(s), 500)
		}
		break
	}
	base, e := url.Parse(link)
	if e != nil {
		return d
	}
	pdfs, applies := map[string]bool{}, map[string]bool{}
	for _, m := range hybridAnchor.FindAllStringSubmatch(raw, -1) {
		href := m[1]
		if href == "" {
			href = m[2]
		}
		u, e := url.Parse(href)
		if e != nil || href == "" {
			continue
		}
		target := CareerOfficialURL(base.ResolveReference(u).String(), domain)
		if target == "" || target == link {
			continue
		}
		title := strings.ToLower(hybridText(m[3]))
		if pdfPath(target) && (strings.Contains(title, "notification") || strings.Contains(title, "advertisement") || strings.Contains(title, "recruitment") || strings.Contains(title, "detailed advt") || strings.Contains(title, "detailed notice") || strings.Contains(title, "engagement of apprentices")) {
			pdfs[target] = true
		}
		if (title == "apply now" || title == "apply online" || title == "online application" || title == "apply here" || title == "click here to apply" || title == "online registration") && !pdfPath(target) {
			applies[target] = true
		}
	}
	if len(pdfs) == 1 {
		for x := range pdfs {
			d.PDF = x
		}
	}
	if len(applies) == 1 {
		for x := range applies {
			d.Apply = x
		}
	}
	return d
}

// Bound the expanded text as well as the input and execution time.
type boundedDetailOutput struct{ buffer bytes.Buffer }

func (b *boundedDetailOutput) Write(p []byte) (int, error) {
	if b.buffer.Len()+len(p) > 512<<10 {
		return 0, fmt.Errorf("PDF text limit exceeded")
	}
	return b.buffer.Write(p)
}
func careerDetailFetch(ctx context.Context, client *http.Client, link, domain string) (CareerDetailsV5, error) {
	d := CareerDetailsV5{}
	if CareerOfficialURL(link, domain) == "" {
		return d, fmt.Errorf("untrusted source")
	}
	if err := hybridRobots(ctx, client, link); err != nil {
		return d, err
	}
	req, e := http.NewRequestWithContext(ctx, "GET", link, nil)
	if e != nil {
		return d, e
	}
	req.Header.Set("User-Agent", "AIClassroomCareerHub/1.0 (public announcements)")
	r, e := client.Do(req)
	if e != nil {
		return d, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return d, fmt.Errorf("HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, (8<<20)+1))
	if e != nil || len(b) > 8<<20 {
		return d, fmt.Errorf("detail too large or unreadable")
	}
	if strings.HasPrefix(string(b), "%PDF-") {
		d.PDF = link
		if _, e := exec.LookPath("pdftotext"); e == nil {
			pc, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(pc, "pdftotext", "-f", "1", "-l", "12", "-layout", "-", "-")
			cmd.Stdin = strings.NewReader(string(b))
			var out boundedDetailOutput
			cmd.Stdout = &out
			if e := cmd.Run(); e == nil {
				d = careerDetailsFromText(out.buffer.String())
				d.PDF = link
			}
		}
		return d, nil
	}
	if !strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "html") {
		return d, fmt.Errorf("unsupported detail type")
	}
	return careerDetailsFromHTML(string(b), link, domain), nil
}

// Independently enrich existing notices in small batches; no per-user network calls.
func StartCareerDetailsV5(db *sql.DB) {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			if e := collectCareerDetailsV5(ctx, db); e != nil {
				log.Printf("Career Hub V5 details: %v", e)
			}
			cancel()
			<-ticker.C
		}
	}()
}
func collectCareerDetailsV5(ctx context.Context, db *sql.DB) error {
	// Claim a global time bucket, avoiding simultaneous local/production enrichment.
	now := time.Now().UTC()
	r, e := db.ExecContext(ctx, `INSERT INTO career_hub_scan_days(day,slot) VALUES($1,$2) ON CONFLICT DO NOTHING`, now.Format("2006-01-02"), 4000+now.Hour()*12+now.Minute()/5)
	if e != nil {
		return e
	}
	n, e := r.RowsAffected()
	if e != nil || n == 0 {
		return e
	}
	rows, e := db.QueryContext(ctx, `WITH ranked AS (
    SELECT n.url, n.source_id, n.title,
        ROW_NUMBER() OVER (
            PARTITION BY n.source_id
            ORDER BY d.checked_at ASC NULLS FIRST,
                     n.checked_at DESC
        ) AS source_rank,
        d.checked_at AS detail_checked
    FROM career_hub_notices n
    LEFT JOIN career_notice_details_v5 d ON d.url = n.url
    WHERE n.checked_at > NOW()-INTERVAL '14 days'
    AND (
        d.checked_at IS NULL
        OR d.checked_at < NOW()-INTERVAL '3 days'
    )
)
SELECT url, source_id, title
FROM ranked
WHERE source_rank <= 3
ORDER BY source_rank,
         detail_checked ASC NULLS FIRST
LIMIT 10`)
	if e != nil {
		return e
	}
	type item struct{ link, id, title string }
	items := []item{}
	for rows.Next() {
		var i item
		if e = rows.Scan(&i.link, &i.id, &i.title); e != nil {
			rows.Close()
			return e
		}
		items = append(items, i)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	sources := map[string]CareerSource{}
	for _, s := range CareerSources() {
		sources[s.ID] = s
	}
	for _, i := range items {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s, ok := sources[i.id]
		if !ok {
			continue
		}
		client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 4 || CareerOfficialURL(r.URL.String(), s.Domain) == "" {
				return http.ErrUseLastResponse
			}
			return nil
		}}
		one, cancel := context.WithTimeout(ctx, 25*time.Second)
		d, e := careerDetailFetch(one, client, i.link, s.Domain)
		if e == nil && d.PDF != "" && d.PDF != i.link {
			if p, pe := careerDetailFetch(one, client, d.PDF, s.Domain); pe == nil {
				mergeCareerDetails(&d, p)
			}
		}
		cancel()
		status := "collected"
		if e != nil {
			status = "unavailable"
		}
		b, _ := json.Marshal(d)
		_, e = db.ExecContext(ctx, `INSERT INTO career_notice_details_v5(url,details,status,checked_at) SELECT url,$2::jsonb,$3,NOW() FROM career_hub_notices WHERE url=$1 ON CONFLICT(url) DO UPDATE SET details=CASE WHEN EXCLUDED.status='collected' THEN career_notice_details_v5.details || COALESCE((SELECT jsonb_object_agg(key,value) FROM jsonb_each(EXCLUDED.details) WHERE value <> '""'::jsonb AND value <> 'null'::jsonb),'{}'::jsonb) ELSE career_notice_details_v5.details END,status=EXCLUDED.status,checked_at=NOW()`, i.link, string(b), status)
		if e != nil {
			return e
		}
		log.Printf("Career Hub V5 detail source=%s status=%s", i.id, status)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil
}
func mergeCareerDetails(d *CareerDetailsV5, p CareerDetailsV5) {
	if p.SourceText != "" {
		d.SourceText = careerV6Source(p.SourceText + " " + d.SourceText)
	}
	if d.Location == "" {
		d.Location = p.Location
	}
	if d.Posted == "" {
		d.Posted = p.Posted
	}
	if d.Apply == "" {
		d.Apply = p.Apply
	}
	if d.Start == "" {
		d.Start = p.Start
	}
	if d.End == "" {
		d.End = p.End
	}
	if d.Qualification == "" {
		d.Qualification = p.Qualification
	}
	if d.Experience == "" {
		d.Experience = p.Experience
	}
	if d.Salary == "" {
		d.Salary = p.Salary
	}
	if d.Vacancies == "" {
		d.Vacancies = p.Vacancies
	}
	if d.Age == "" {
		d.Age = p.Age
	}
	if d.Fee == "" {
		d.Fee = p.Fee
	}
	if d.Duration == "" {
		d.Duration = p.Duration
	}
}

func attachCareerDetails(n *CareerNotice, first sql.NullTime, raw []byte) {
	n.Description = v74Display(n.Description)
	n.Eligibility = v74Display(n.Eligibility)
	if first.Valid {
		v := first.Time
		n.FirstSeenAt = &v
	}
	var d CareerDetailsV5
	if json.Unmarshal(raw, &d) == nil {
		v74CleanDetails(&d)
		d.SourceText = "" // Internal extraction input, not API payload.
		n.Details = &d
		if d.Experience != "" {
			n.Eligibility = careerClip(n.Eligibility+" | Experience: "+d.Experience, 2200)
		}
		if d.Qualification != "" {
			n.Eligibility = careerClip(n.Eligibility+" | Qualification: "+d.Qualification, 2600)
		}
		if d.Salary != "" {
			n.Eligibility = careerClip(n.Eligibility+" | Salary: "+d.Salary, 3000)
		}
		if d.Location != "" {
			n.Description = careerClip("Location: "+d.Location+" | "+n.Description, 1500)
		}
	}
}

// Reserve no extra credits: substitute a missing official source into the existing slot.
func careerFallbackSource(ctx context.Context, db *sql.DB, now time.Time, slot int) (CareerSource, bool) {
	candidates := []CareerSource{}
	for _, h := range expandedCareerSources() {
		s := h.Source
		switch s.Category {
		case "MNC Jobs", "Government Jobs", "Scholarships", "Apprenticeships", "Internships":
		default:
			continue
		}
		var count int
		if e := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM career_hub_notices WHERE source_id=$1 AND checked_at>NOW()-INTERVAL '3 days'`, s.ID).Scan(&count); e != nil {
			return CareerSource{}, false
		}
		if count != 0 {
			continue
		}
		if s.Query == "" {
			s.Query = s.Name + " current official recruitment notification application vacancy posting"
		}
		candidates = append(candidates, s)
	}
	if len(candidates) == 0 {
		return CareerSource{}, false
	}
	return candidates[(int(now.Unix()/86400)+slot)%len(candidates)], true
}
func careerV5DiscoveryAccept(s CareerSource, n CareerNotice) bool {
	if strings.HasPrefix(s.ID, "intern-") {
		return internshipPosting(n.Title, n.URL)
	}
	switch s.Category {
	case "MNC Jobs", "Government Jobs", "Scholarships", "Apprenticeships", "Internships":
		if n.URL == s.URL {
			return false
		}
		return expandedRelevant(s.Category, n.Title, n.URL)
	default:
		return n.URL != s.URL
	}
}

func careerExtraFieldsV52(text string, d *CareerDetailsV5) {
	if d.Start == "" {
		d.Start = dateField(text,
			"date of commencement of application",
			"starting date of application",
			"start date for online registration",
			"opening date for online registration",
			"online application start date",
			"opening date of online application",
		)
	}

	if d.End == "" {
		d.End = dateField(text,
			"last date for receipt of applications",
			"closing date of online application",
			"last date for submission of online application",
			"last date of online registration",
			"end date for online registration",
			"online application closing date",
			"last date for registration",
		)
	}

	if d.Posted == "" {
		d.Posted = dateField(text,
			"publication date",
			"date of publication",
			"advertisement date",
			"notification date",
		)
	}

	section := func(labels ...string) string {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			heading := strings.Trim(
				strings.ToLower(strings.TrimSpace(line)),
				": ",
			)

			for _, label := range labels {
				if heading != label {
					continue
				}

				for k := i + 1; k < len(lines) && k <= i+3; k++ {
					value := strings.TrimSpace(lines[k])
					if value == "" {
						continue
					}
					if strings.HasSuffix(value, ":") {
						break
					}
					return careerClip(value, 500)
				}
			}
		}
		return ""
	}

	if d.Qualification == "" {
		d.Qualification = section(
			"qualifications",
			"minimum qualifications",
			"required qualifications",
			"educational qualification",
			"education requirements",
		)
	}

	if d.Experience == "" {
		d.Experience = section(
			"experience",
			"work experience",
			"required experience",
			"experience requirements",
		)
	}

	if d.Salary == "" {
		d.Salary = section(
			"salary", "compensation", "pay scale",
			"stipend", "remuneration",
		)
	}

	if d.Location == "" {
		d.Location = section(
			"location", "job location", "place of posting",
		)
	}

	if d.Vacancies == "" {
		d.Vacancies = detailField(text,
			"number of posts", "total posts",
			"no. of vacancies",
		)
	}
}

func careerStructuredFieldsV52(j map[string]any, d *CareerDetailsV5) {
	clean := func(v any) string {
		return careerClip(
			hybridText(html.UnescapeString(detailString(v))), 500,
		)
	}

	obj := func(v any) map[string]any {
		m, _ := v.(map[string]any)
		return m
	}

	number := func(v any) string {
		switch x := v.(type) {
		case float64:
			return fmt.Sprintf("%g", x)
		case string:
			return strings.TrimSpace(x)
		}
		return ""
	}

	if description := clean(j["qualifications"]); description != "" {
		d.Qualification = description
	}

	if d.Qualification == "" {
		education := obj(j["educationRequirements"])
		if education != nil {
			d.Qualification = clean(education["credentialCategory"])
		}
	}

	if d.Experience == "" {
		experience := obj(j["experienceRequirements"])
		if experience != nil {
			months := number(experience["monthsOfExperience"])
			if months != "" {
				d.Experience = months + " months"
			}
		}
	}

	locations := []string{}

	addLocation := func(v any) {
		place := obj(v)
		address := obj(place["address"])

		if address == nil {
			if a := clean(place["address"]); a != "" {
				locations = append(locations, a)
			}
			return
		}

		parts := []string{}
		for _, key := range []string{
			"addressLocality", "addressRegion", "addressCountry",
		} {
			value := clean(address[key])
			if value == "" && key == "addressCountry" {
				value = clean(obj(address[key])["name"])
			}
			if value != "" {
				parts = append(parts, value)
			}
		}

		if len(parts) > 0 {
			locations = append(locations, strings.Join(parts, ", "))
		}
	}

	switch location := j["jobLocation"].(type) {
	case []any:
		for _, value := range location {
			addLocation(value)
		}
	case map[string]any:
		addLocation(location)
	}

	if len(locations) > 0 {
		d.Location = careerClip(strings.Join(locations, " | "), 500)
	} else if d.Location == "" &&
		detailString(j["jobLocationType"]) == "TELECOMMUTE" {
		d.Location = "Remote"
	}

	salary := obj(j["baseSalary"])
	if salary != nil {
		currency := clean(salary["currency"])
		value := obj(salary["value"])

		amount := number(salary["value"])
		unit := ""

		if value != nil {
			amount = number(value["value"])
			min := number(value["minValue"])
			max := number(value["maxValue"])
			unit = clean(value["unitText"])

			if amount == "" && min != "" && max != "" {
				amount = min + " - " + max
			}
		}

		if amount != "" {
			d.Salary = strings.TrimSpace(currency + " " + amount)
			if unit != "" {
				d.Salary += " / " + strings.ToLower(unit)
			}
		}
	}

	if d.Vacancies == "" {
		d.Vacancies = number(j["totalJobOpenings"])
	}
}

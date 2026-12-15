package services

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type hybridSource struct {
	Source         CareerSource
	Endpoint, Kind string
}

func hybridSources() []hybridSource {
	return append([]hybridSource{
		{careerSource("pib-career", "PIB recruitment announcements", "https://www.pib.gov.in/ViewRss.aspx?lang=1&reg=1", "Government Jobs", "India", "pib.gov.in", "", "Government press releases; announcements are not confirmed vacancies.", higherLevels), "https://pib.gov.in/RssMain.aspx?ModId=6&Lang=1&Regid=1", "rss"},
		{careerSource("isro-direct", "ISRO recruitment notices", "https://www.isro.gov.in/Careers.html", "Government Jobs", "India", "isro.gov.in", "", "Official recruitment announcements; verify opening and closing dates.", higherLevels), "https://www.isro.gov.in/Careers.html", "html"},
		{careerSource("telangana-gcc", "Invest Telangana GCC announcements", "https://invest.telangana.gov.in/category/it-and-gcc/", "GCC Opportunities", "India", "invest.telangana.gov.in", "", "Official investment announcements; not confirmed vacancies or recruitment contacts.", higherLevels), "https://invest.telangana.gov.in/category/it-and-gcc/", "gcc"},
	}, expandedCareerSources()...)
}
func hybridDirectory() []CareerSource {
	out := []CareerSource{}
	for _, s := range hybridSources() {
		out = append(out, s.Source)
	}
	out = append(out, additionalPublicDirectory()...)
	return append(out, discoveryCareerDirectory()...)
}
func isDirectCareerSource(id string) bool {
	if publicBoardToken(id) != "" || legacyDirectSource(id) {
		return true
	}
	for _, s := range hybridSources() {
		if s.Source.ID == id {
			return true
		}
	}
	return false
}

var hybridTags = regexp.MustCompile(`(?s)<[^>]*>`)
var hybridAnchor = regexp.MustCompile(`(?is)<a\b[^>]*\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>(.*?)</a\s*>`)

func hybridText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(hybridTags.ReplaceAllString(s, " "))), " ")
}
func hybridRelevant(kind, title string) bool {
	s := strings.ToLower(title)
	words := []string{"recruitment", "vacanc", "apprentice", "applications invited", "inviting applications", "job fair"}
	if kind == "gcc" {
		words = []string{"global capability", "global value", "global innovation", "technology center", "technology centre", "global solutions", "gcc", "global hub", "centre of excellence", "beauty-tech"}
	}
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}
func parseHybrid(s hybridSource, body []byte, now time.Time) ([]CareerNotice, error) {
	out := []CareerNotice{}
	seen := map[string]bool{}
	base, err := url.Parse(s.Endpoint)
	if err != nil {
		return nil, err
	}
	add := func(raw, title, desc string) {
		title = hybridText(title)
		if len(title) < 5 || ((s.Kind != "expanded" && s.Kind != "expanded-rss") && (len(title) < 15 || !hybridRelevant(s.Kind, title))) {
			return
		}
		u, e := url.Parse(html.UnescapeString(strings.TrimSpace(raw)))
		if e != nil {
			return
		}
		link := CareerOfficialURL(base.ResolveReference(u).String(), s.Source.Domain)
		if link == "" || seen[link] || link == s.Endpoint || (strings.HasPrefix(s.Source.ID, "intern-") && !internshipPosting(title, link)) || ((s.Kind == "expanded" || s.Kind == "expanded-rss") && !expandedRelevant(s.Source.Category, title, link)) {
			return
		}
		seen[link] = true
		how := "Read official notice and verify application status."
		if s.Kind == "gcc" {
			how = "Announcement only. Check company careers website; GCC head, hiring status and recruitment contact not verified."
		}
		out = append(out, CareerNotice{URL: link, SourceID: s.Source.ID, Title: careerClip(title, 240), Description: careerClip(hybridText(desc), 700), HowToApply: how, CheckedAt: now.UTC()})
	}
	if s.Kind == "rss" || s.Kind == "expanded-rss" {
		var feed struct {
			Channel struct {
				Items []struct {
					Title       string `xml:"title"`
					Link        string `xml:"link"`
					Description string `xml:"description"`
				} `xml:"item"`
			} `xml:"channel"`
			XMLName xml.Name `xml:"rss"`
		}
		if err := xml.Unmarshal(body, &feed); err != nil {
			return nil, err
		}
		for _, i := range feed.Channel.Items {
			add(i.Link, i.Title, i.Description)
		}
	} else {
		for _, m := range hybridAnchor.FindAllStringSubmatch(string(body), -1) {
			link := m[1]
			if link == "" {
				link = m[2]
			}
			add(link, m[3], "")
		}
	}
	expandedTableLinks(s, body, add)
	if len(out) > 50 {
		out = out[:50]
	}
	return out, nil
}
func collectHybrid(ctx context.Context, db *sql.DB, s hybridSource) error {
	// A separate slot namespace, shared across instances; at most one attempt per UTC day/source.
	slot := 1000
	for i, x := range hybridSources() {
		if x.Source.ID == s.Source.ID {
			slot += i
			break
		}
	}
	result, err := db.ExecContext(ctx, `INSERT INTO career_hub_scan_days(day,slot) VALUES($1,$2) ON CONFLICT DO NOTHING`, time.Now().UTC().Format("2006-01-02"), slot)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 4 || CareerOfficialURL(r.URL.String(), s.Source.Domain) == "" {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	if s.Kind != "rss" {
		if err := hybridRobots(ctx, client, s.Endpoint); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "AIClassroomCareerHub/1.0 (public announcements)")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("source HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20+1))
	if err != nil {
		return err
	}
	if len(body) > 4<<20 {
		return fmt.Errorf("source response too large")
	}
	items, err := parseHybrid(s, body, time.Now())
	if err != nil {
		return err
	}
	if feedItems, ok := expandedFeed(ctx, client, s, body); ok {
		items = feedItems
		s.Kind = "expanded-rss"
	}
	enrichExpandedMNC(ctx, client, s, items)
	if err = StoreCareerNotices(ctx, db, items); err != nil {
		return err
	}
	log.Printf("Career Hub: provider=%s source=%s stored=%d", s.Kind, s.Source.ID, len(items))
	return nil
}
func StartHybridCollector(db *sql.DB) {
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			for _, s := range hybridSources() {
				ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
				err := collectHybrid(ctx, db, s)
				cancel()
				if err != nil {
					log.Printf("Career Hub: hybrid source=%s failed: %v", s.Source.ID, err)
				}
			}
			<-ticker.C
		}
	}()
}

// Conservative robots check: reject any applicable nonempty Disallow, even when
// another Allow rule might permit the page. Do not bypass blocks.
func hybridRobots(ctx context.Context, client *http.Client, endpoint string) error {
	u, e := url.Parse(endpoint)
	if e != nil {
		return e
	}
	u.Path = "/robots.txt"
	u.RawQuery = ""
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return e
	}
	req.Header.Set("User-Agent", "AIClassroomCareerHub/1.0")
	r, e := client.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return nil
	}
	if r.StatusCode != 200 {
		return fmt.Errorf("robots HTTP %d; skipping scrape", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 256<<10+1))
	if e != nil {
		return e
	}
	if len(b) > 256<<10 {
		return fmt.Errorf("robots too large")
	}
	if strings.Contains(strings.ToLower(string(b)), "<html") {
		return fmt.Errorf("invalid robots response")
	}
	return hybridRobotsRules(string(b), u.Path, endpoint)
}
func hybridRobotsRules(body, path, endpoint string) error {
	target, e := url.Parse(endpoint)
	if e != nil {
		return e
	}
	path = target.EscapedPath()
	if target.RawQuery != "" {
		path += "?" + target.RawQuery
	}
	active, hadRule := false, false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := strings.ToLower(strings.TrimSpace(parts[0])), strings.TrimSpace(parts[1])
		switch key {
		case "user-agent":
			if hadRule {
				active = false
				hadRule = false
			}
			agent := strings.ToLower(val)
			active = active || agent == "*" || strings.Contains("aiclassroomcareerhub", agent)
		case "disallow":
			hadRule = true
			if active && val != "" {
				pattern := regexp.QuoteMeta(strings.TrimSuffix(val, "$"))
				pattern = strings.ReplaceAll(pattern, `\*`, ".*")
				if strings.HasSuffix(val, "$") {
					pattern += "$"
				}
				matched, _ := regexp.MatchString("^"+pattern, path)
				if matched {
					return fmt.Errorf("robots disallows target")
				}
			}
		case "allow":
			hadRule = true
		case "crawl-delay":
			if active {
				return fmt.Errorf("robots crawl-delay present; skipping scrape")
			}
		}
	}
	return nil
}

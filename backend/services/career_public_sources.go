package services

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type publicCareerBoard struct{ ID, Token, Name string }

func publicCareerBoards() []publicCareerBoard {
	return []publicCareerBoard{{"mongodb", "mongodb", "MongoDB Careers"}, {"sigmoid-gh", "sigmoid", "Sigmoid"}, {"capco-gh", "capco", "Capco"}, {"sonicwall-gh", "sonicwall", "SonicWall"}}
}
func publicBoardToken(id string) string {
	for _, b := range publicCareerBoards() {
		if b.ID == id {
			return b.Token
		}
	}
	return ""
}
func additionalPublicDirectory() []CareerSource {
	out := []CareerSource{}
	for _, b := range publicCareerBoards() {
		if b.ID == "mongodb" {
			continue
		}
		out = append(out, careerSource(b.ID, b.Name, "https://job-boards.greenhouse.io/"+b.Token, "Software / IT", "International", "job-boards.greenhouse.io", "", "Public company job board; eligibility, salary and location depend on each posting.", higherLevels))
	}
	return out
}
func publicBoardJobURL(raw string, s CareerSource) string {
	link := CareerOfficialURL(raw, s.Domain)
	if link == "" {
		return ""
	}
	if s.ID == "mongodb" || publicBoardToken(s.ID) == "" {
		return link
	}
	prefix := "https://job-boards.greenhouse.io/" + publicBoardToken(s.ID) + "/jobs/"
	if !strings.HasPrefix(link, prefix) {
		return ""
	}
	return link
}

// Keep budget and source reservation independent of user preferences. UTC 6-hour buckets.
func reservePublicBoard(ctx context.Context, db *sql.DB, id string) (bool, error) {
	for i, b := range publicCareerBoards() {
		if b.ID == id {
			now := time.Now().UTC()
			slot := 3000 + i*4 + now.Hour()/6
			r, e := db.ExecContext(ctx, `INSERT INTO career_hub_scan_days(day,slot) VALUES($1,$2) ON CONFLICT DO NOTHING`, now.Format("2006-01-02"), slot)
			if e != nil {
				return false, e
			}
			n, e := r.RowsAffected()
			return n == 1, e
		}
	}
	return false, fmt.Errorf("unknown board")
}

// Discovery is constrained to reviewed official domains; it is not unrestricted web crawling.
func discoveryCareerDirectory() []CareerSource {
	return []CareerSource{
		careerSource("investindia-gcc", "Invest India GCC announcements", "https://www.investindia.gov.in/", "GCC Opportunities", "India", "investindia.gov.in", "new global capability center India GCC opening hiring announcement", "Investment news, not verified job vacancies.", higherLevels),
		careerSource("sigmoid-discovery", "Sigmoid Careers", "https://www.sigmoid.com/", "Software / IT", "International", "sigmoid.com", "careers AI engineer generative AI backend developer fresher jobs", "Official employer discovery; verify job-specific details.", higherLevels),
		careerSource("capco-discovery", "Capco Careers", "https://www.capco.com/", "Software / IT", "International", "capco.com", "careers AI engineer Java backend developer graduate hiring", "Official employer discovery; verify job-specific details.", higherLevels),
	}
}

func firecrawlDiscoveryEligible(s CareerSource) bool {
	switch s.Category {
	case "Internships":
		return strings.HasPrefix(s.ID, "intern-")
	case "Software / IT", "Private Jobs", "Non-IT / Core", "GCC Opportunities", "Government Jobs":
		return !isDirectCareerSource(s.ID)
	}
	return false
}

package services

import (
	"context"
	"database/sql"
	"fmt"
	"log"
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

// Reserve a normal board scan or a bounded Capco recovery scan.
// Keep the exact reservation identity for safe failure recovery.
func reserveCareerBoardV52(
	ctx context.Context, db *sql.DB, id string,
) (bool, func(), error) {
	noop := func() {}

	for i, board := range publicCareerBoards() {
		if board.ID != id {
			continue
		}

		now := time.Now().UTC()
		day := now.Format("2006-01-02")
		slots := []int{3000 + i*4 + now.Hour()/6}

		if id == "capco-gh" {
			var missing int
			err := db.QueryRowContext(ctx, `
                SELECT COUNT(*)
                FROM career_hub_notices n
                LEFT JOIN career_notice_details_v5 d
                    ON n.url=d.url
                WHERE n.source_id=$1
                AND COALESCE(d.details->>'location','')=''
            `, id).Scan(&missing)

			if err != nil {
				return false, noop, err
			}

			if missing > 20 {
				slots = append(slots, 5000+i)
			}
		}

		for _, slot := range slots {
			r, err := db.ExecContext(ctx, `
                INSERT INTO career_hub_scan_days(day,slot)
                VALUES($1,$2)
                ON CONFLICT DO NOTHING
            `, day, slot)

			if err != nil {
				return false, noop, err
			}

			count, err := r.RowsAffected()
			if err != nil {
				return false, noop, err
			}

			if count == 1 {
				reservedSlot := slot
				release := func() {
					cleanup, cancel := context.WithTimeout(
						context.Background(), 5*time.Second,
					)
					defer cancel()

					_, err := db.ExecContext(cleanup, `
                        DELETE FROM career_hub_scan_days
                        WHERE day=$1 AND slot=$2
                    `, day, reservedSlot)

					if err != nil {
						log.Printf(
							"Career Hub: reservation recovery failed source=%s error=%v",
							id, err,
						)
					}
				}
				return true, release, nil
			}
		}

		return false, noop, nil
	}

	return false, noop, fmt.Errorf("unknown board")
}

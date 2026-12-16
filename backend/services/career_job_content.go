package services

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var jobHidden = regexp.MustCompile(`(?is)<(?:script|style)\b[^>]*>.*?</(?:script|style)\s*>`)
var jobBreak = regexp.MustCompile(`(?is)</?(?:p|li|div|br|h[1-6]|tr|section)\b[^>]*>`)
var jobExperienceLine = regexp.MustCompile(`(?i)\b(?:experience|freshers?|graduate trainee|entry.level|new grad|qualification|years?|yrs?)\b`)

// Preserve actual excerpts, not generated eligibility claims.
func jobContent(raw string) (string, string) {
	raw = v74Clean(html.UnescapeString(raw))
	raw = jobHidden.ReplaceAllString(raw, " ")
	raw = jobBreak.ReplaceAllString(raw, "\n")
	text := hybridText(raw)
	parts := []string{}
	used := 0
	for _, line := range strings.Split(raw, "\n") {
		line = hybridText(line)
		if len(line) > 0 && jobExperienceLine.MatchString(line) {
			line = careerClip(line, 350)
			if used+len(line) > 1400 {
				break
			}
			parts = append(parts, line)
			used += len(line)
		}
	}
	// Include explicit monthly pay evidence if it appears elsewhere.
	if match := monthlyPay.FindString(text); match != "" {
		parts = append(parts, match)
	}
	return careerClip(text, 550), careerClip(strings.Join(parts, " | "), 1600)
}

// Detail requests are deliberately bounded, same-domain, and robots-checked.
func enrichExpandedMNC(ctx context.Context, client *http.Client, s hybridSource, items []CareerNotice) {
	if s.Source.Category != "MNC Jobs" {
		return
	}
	count := 0
	// Prefer entry-level titles, then inspect other titles with unknown requirements.
	order := []int{}
	for i, n := range items {
		if expFresh.MatchString(n.Title) {
			order = append(order, i)
		}
	}
	for i, n := range items {
		if !expFresh.MatchString(n.Title) && !expSenior.MatchString(n.Title) {
			order = append(order, i)
		}
	}
	for _, i := range order {
		if count >= 3 || ctx.Err() != nil {
			break
		}
		count++
		n := &items[i]
		if CareerOfficialURL(n.URL, s.Source.Domain) == "" {
			continue
		}
		one, cancel := context.WithTimeout(ctx, 8*time.Second)
		func() {
			defer cancel()
			if hybridRobots(one, client, n.URL) != nil {
				return
			}
			req, e := http.NewRequestWithContext(one, http.MethodGet, n.URL, nil)
			if e != nil {
				return
			}
			req.Header.Set("User-Agent", "AIClassroomCareerHub/1.0 (public announcements)")
			r, e := client.Do(req)
			if e != nil {
				return
			}
			defer r.Body.Close()
			if r.StatusCode != 200 {
				return
			}
			b, e := io.ReadAll(io.LimitReader(r.Body, (2<<20)+1))
			if e != nil || len(b) > 2<<20 {
				return
			}
			description, eligibility := jobContent(string(b))
			if eligibility != "" {
				n.Eligibility = eligibility
				n.Description = description
			}
		}()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

var jobRows = regexp.MustCompile(`(?is)<tr\b[^>]*>.*?</tr\s*>`)

// Some banks render the vacancy title beside a generic "download" link.
func expandedTableLinks(s hybridSource, body []byte, add func(string, string, string)) {
	if s.Kind != "expanded" || s.Source.Category == "MNC Jobs" {
		return
	}
	for _, row := range jobRows.FindAllString(string(body), -1) {
		title := careerClip(hybridText(row), 240)
		if len(title) < 8 {
			continue
		}
		for _, m := range hybridAnchor.FindAllStringSubmatch(row, -1) {
			link := m[1]
			if link == "" {
				link = m[2]
			}
			u, e := url.Parse(html.UnescapeString(link))
			if e != nil || link == "" || u.Scheme == "javascript" || strings.HasPrefix(link, "#") {
				continue
			}
			add(link, title, "")
		}
	}
}

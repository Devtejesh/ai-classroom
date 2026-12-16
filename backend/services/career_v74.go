package services

import (
	"html"
	"regexp"
	"strings"
)

// Clean escaped HTML as well as ordinary markup. Never render source markup.
var v74Tag = regexp.MustCompile(`(?is)<\s*/?\s*[a-z][a-z0-9:_-]*(?:\s[^<>]*?)?/?>`)
var v74Noise = func() []*regexp.Regexp {
	var patterns []*regexp.Regexp
	for _, tag := range strings.Fields("script style noscript svg iframe header footer nav aside button form select template") {
		patterns = append(patterns, regexp.MustCompile(`(?is)<`+tag+`\b[^>]*>.*?</`+tag+`\s*>`))
	}
	return patterns
}()
var v74Break = regexp.MustCompile(`(?is)</?(?:p|li|div|br|h[1-6]|tr|section|article|main|table)\b[^>]*>`)
var v74Cell = regexp.MustCompile(`(?is)</(?:td|th)\s*>`)
var v74Junk = regexp.MustCompile(`(?i)(?:navigation menu|skip to main content|screen reader access|accessibility options?|innerpagebanners|innerpagetitle|asset publisher|corporate profile|enable dark theme|enable light theme|increase font|decrease font|select language|\b(?:onclick|aria-label|tabindex|data-toggle|class)\s*=)`)

func v74Clean(raw string) string {
	for i := 0; i < 3; i++ {
		next := html.UnescapeString(raw)
		if next == raw {
			break
		}
		raw = next
	}
	for _, pattern := range v74Noise {
		raw = pattern.ReplaceAllString(raw, "\n")
	}
	raw = v74Break.ReplaceAllString(raw, "\n")
	raw = v74Cell.ReplaceAllString(raw, "  ")
	raw = v74Tag.ReplaceAllString(raw, " ")
	lines := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || v74Junk.MatchString(line) {
			continue
		}
		// Preserve table columns for downstream extraction.
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
func v74Display(s string) string { return strings.Join(strings.Fields(v74Clean(s)), " ") }

var v74Start = regexp.MustCompile(`(?i)(?:commencement|opening|start(?:ing)?)(?: date)? (?:of |for )?(?:online )?(?:applications?|registration|submission)(?: of (?:online )?applications?)?|(?:online )?(?:applications?|registration) (?:start(?:s|ing)?|open(?:s|ing)?|commence(?:s)?)(?: date)?|date of opening`)
var v74End = regexp.MustCompile(`(?i)(?:last|closing|end)(?: date)? (?:of |for )?(?:receipt of |submission of )?(?:online )?(?:applications?|registration)|(?:online )?(?:applications?|registration) (?:deadline|last date|closing date|close(?:s)?|end(?:s)?)|last date to apply|apply (?:by|before)`)
var v74Exclude = regexp.MustCompile(`(?i)\b(?:exam(?:ination)?|interview|admit card|result|payment|fee|age reckoning|cut.off)\b`)
var v74Labels = []struct {
	label   string
	pattern *regexp.Regexp
}{
	{"vacancies", regexp.MustCompile(`(?i)^(?:total\s+(?:no\.?\s+of\s+|number\s+of\s+)?(?:vacancies|posts|seats)|(?:no\.?|number)\s+of\s+(?:vacancies|posts|seats)|vacancies|total job openings)\b`)},
	{"qualification", regexp.MustCompile(`(?i)^(?:essential (?:educational )?qualifications?|minimum (?:educational )?qualifications?|educational qualifications?|qualifications?|education requirements|eligibility criteria|eligibility)\b`)},
	{"experience", regexp.MustCompile(`(?i)^(?:minimum|required|relevant|work|professional|post.qualification)?\s*experience(?: requirements)?\b`)},
	{"age", regexp.MustCompile(`(?i)^(?:age limit|age criteria|maximum age|minimum age)\b`)},
	{"salary", regexp.MustCompile(`(?i)^(?:monthly stipend|stipend|salary|pay scale|remuneration|compensation|funding)\b`)},
	{"duration", regexp.MustCompile(`(?i)^(?:duration|internship duration|training duration|course duration)\b`)},
	{"fee", regexp.MustCompile(`(?i)^(?:application fee|registration fee|examination fee)\b`)},
	{"location", regexp.MustCompile(`(?i)^(?:job location|location|place of posting|work location)\b`)},
}

func v74Fields(text string, d *CareerDetailsV5) {
	lines := strings.Split(v74Clean(text), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(strings.TrimLeft(line, "#*| "))
		line = strings.ReplaceAll(line, "**", "")
		if !v74Exclude.MatchString(line) {
			for _, item := range []struct {
				r    *regexp.Regexp
				dest *string
			}{{v74Start, &d.Start}, {v74End, &d.End}} {
				if *item.dest != "" {
					continue
				}
				loc := item.r.FindStringIndex(line)
				if loc == nil {
					continue
				}
				tail := line[loc[1]:]
				dates := detailDate.FindAllString(tail, -1)
				if len(dates) == 0 && i+1 < len(lines) && strings.Trim(tail, " :–—-|") == "" {
					dates = detailDate.FindAllString(lines[i+1], -1)
				}
				if len(dates) == 1 {
					*item.dest = normalizeCareerDate(dates[0])
				}
			}
		}
		for _, f := range v74Labels {
			loc := f.pattern.FindStringIndex(line)
			if loc == nil {
				continue
			}
			var dest *string
			switch f.label {
			case "vacancies":
				dest = &d.Vacancies
			case "qualification":
				dest = &d.Qualification
			case "experience":
				dest = &d.Experience
			case "age":
				dest = &d.Age
			case "salary":
				dest = &d.Salary
			case "duration":
				dest = &d.Duration
			case "fee":
				dest = &d.Fee
			case "location":
				dest = &d.Location
			}
			if *dest != "" {
				continue
			}
			tail := strings.TrimSpace(line[loc[1]:])
			tail = strings.TrimLeft(tail, ":–—-| ")
			if tail == "" && i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				isHeading := false
				for _, other := range v74Labels {
					if other.pattern.MatchString(next) {
						isHeading = true
						break
					}
				}
				if !isHeading && !v74Start.MatchString(next) && !v74End.MatchString(next) {
					tail = next
				}
			}
			if tail != "" {
				*dest = careerClip(v74Display(tail), 500)
			}
		}
	}
	if d.Start != "" && d.End != "" && d.Start > d.End {
		d.Start = ""
		d.End = ""
	}
}
func v74CleanDetails(d *CareerDetailsV5) {
	for _, p := range []*string{&d.Qualification, &d.Experience, &d.Salary, &d.Location, &d.Vacancies, &d.Age, &d.Fee, &d.Duration, &d.Description} {
		*p = v74Display(*p)
	}
	for _, p := range []*string{&d.Start, &d.End, &d.Posted} {
		*p = normalizeCareerDate(*p)
	}
	if d.Start != "" && d.End != "" && d.Start > d.End {
		d.Start = ""
		d.End = ""
	}
}

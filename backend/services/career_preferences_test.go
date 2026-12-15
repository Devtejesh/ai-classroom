package services

import (
	"testing"
	"time"
)

func TestPersonalJobMatching(t *testing.T) {
	p := JobPreferences{Roles: []string{"GenAI Engineer", "Go Developer", "Java Developer"}, IncludeMNC: true, MaxExperience: 1, MinMonthlySalary: 25000}
	s := CareerSource{ID: "deloitte-direct", Name: "Deloitte", Category: "MNC Jobs", Domain: "deloitte.com"}
	for _, tc := range []struct {
		title, description, status string
		ok                         bool
	}{{"Graduate Trainee", "Freshers welcome", "matched", true}, {"Analyst", "3 years experience", "", false}, {"Analyst", "", "review", true}, {"Analyst", "0–1 years experience; INR 20000 per month", "", false}, {"Senior Analyst", "", "", false}} {
		n := CareerNotice{Title: tc.title, URL: "https://deloitte.com/job/123", Description: tc.description}
		j, ok := matchPersonalJob(n, s, p, nil)
		if ok != tc.ok || (ok && j.MatchStatus != tc.status) {
			t.Errorf("%s: got %v %s", tc.title, ok, j.MatchStatus)
		}
	}
	s = CareerSource{ID: "other", Name: "Other", Category: "Software / IT", Domain: "example.com"}
	for _, tc := range []struct {
		title string
		ok    bool
	}{{"Golang Developer", true}, {"Generative AI Engineer", true}, {"JavaScript Developer", false}, {"Sales Manager", false}} {
		_, ok := matchPersonalJob(CareerNotice{URL: "https://example.com/job/1", Title: tc.title}, s, p, nil)
		if ok != tc.ok {
			t.Error(tc.title, ok)
		}
	}
}
func TestPreferencesNormalization(t *testing.T) {
	p, e := NormalizeJobPreferences(JobPreferences{Roles: []string{" Go Developer ", "go developer", ""}, MaxExperience: 1})
	if e != nil || len(p.Roles) != 1 || p.Roles[0] != "Go Developer" {
		t.Fatal(p, e)
	}
	if _, e = NormalizeJobPreferences(JobPreferences{MaxExperience: -1}); e == nil {
		t.Fatal("expected validation error")
	}
}
func TestExpandedCareerParser(t *testing.T) {
	for _, s := range expandedCareerSources() {
		if s.Source.ID == "wipro-direct" {
			body := []byte(`<a href="/job/Hyderabad-Analyst/123/">Graduate Trainee</a><a href="/careers">View jobs</a><a href="https://evil.example/job/1">Java Developer</a>`)
			n, e := parseHybrid(s, body, time.Now())
			if e != nil || len(n) != 1 || n[0].Title != "Graduate Trainee" {
				t.Fatal(n, e)
			}
			return
		}
	}
	t.Fatal("missing Wipro source")
}
func TestExpandedCategories(t *testing.T) {
	if !expandedRelevant("Scholarships", "Applications invited for scholarship", "https://example.com/s") || !expandedRelevant("Apprenticeships", "Engagement of apprentice", "https://example.com/a") || !expandedRelevant("Internships", "Paid internship applications invited", "https://example.com/i") || expandedRelevant("Government Jobs", "Recruitment final result declared", "https://example.com/r") {
		t.Fatal("category matching")
	}
}
func TestAdvertisedRSS(t *testing.T) {
	s := hybridSource{Source: CareerSource{Domain: "example.com"}, Endpoint: "https://example.com/jobs", Kind: "expanded"}
	if got := advertisedRSS([]byte(`<link rel="alternate" href="https://evil.example/rss" type="application/rss+xml"><link href="/feed.xml" type="application/rss+xml" rel="alternate">`), s); got != "https://example.com/feed.xml" {
		t.Fatal(got)
	}
}

func TestPublicBoardIsolation(t *testing.T) {
	s := CareerSource{ID: "capco-gh", Domain: "job-boards.greenhouse.io"}
	if publicBoardJobURL("https://job-boards.greenhouse.io/capco/jobs/123", s) == "" || publicBoardJobURL("https://job-boards.greenhouse.io/other/jobs/123", s) != "" {
		t.Fatal("tenant isolation failed")
	}
}
func TestJobContentEvidence(t *testing.T) {
	_, e := jobContent(`&lt;p&gt;Minimum 3 years of professional experience&lt;/p&gt;&lt;p&gt;INR 30000 per month&lt;/p&gt;`)
	n := experienceEvidence("Backend Developer", e)
	if n == nil || *n != 3 {
		t.Fatal(e, n)
	}
	salary := salaryEvidence(e)
	if salary == nil || *salary != 30000 {
		t.Fatal(e, salary)
	}
	if experienceEvidence("Backend Developer", "Company founded 20 years ago") != nil {
		t.Fatal("company age is not experience")
	}
}

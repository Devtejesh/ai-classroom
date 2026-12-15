package services

import "testing"

func TestInternshipPosting(t *testing.T) {
	cases := []struct {
		title, link string
		want        bool
	}{
		{"Software Engineering Intern", "https://jobs.apple.com/en-in/details/200690125/software-engineering-intern", true},
		{"AI Research Intern", "https://careers.example.com/job/ai-intern", true},
		{"Internships for students", "https://www.amazon.jobs/teams/internships-for-students", false},
		{"Internships", "https://openai.com/careers/emerging-talent/", false},
		{"Senior AI Engineer", "https://example.com/job/12345", false},
		{"Internship opportunities", "https://example.com/jobs/123456", false},
	}
	for _, c := range cases {
		if internshipPosting(c.title, c.link) != c.want {
			t.Errorf("unexpected classification: %s", c.title)
		}
	}
}
func TestInternshipRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, x := range internshipSources() {
		if seen[x.Source.ID] || CareerOfficialURL(x.Endpoint, x.Source.Domain) == "" {
			t.Fatalf("invalid or duplicate %s", x.Source.ID)
		}
		seen[x.Source.ID] = true
	}
	if len(seen) != 40 {
		t.Fatalf("want 40 sources, got %d", len(seen))
	}
}
func TestDiscoveryAlternates(t *testing.T) {
	s := []CareerSource{{ID: "intern-a"}, {ID: "general"}}
	if chooseCareerDiscovery(s, 0, 1, 0).ID != "intern-a" || chooseCareerDiscovery(s, 1, 1, 0).ID != "general" {
		t.Fatal("rotation failed")
	}
}

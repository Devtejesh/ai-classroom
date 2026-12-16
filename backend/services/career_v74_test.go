package services

import (
	"strings"
	"testing"
)

func TestV74EscapedNavigation(t *testing.T) {
	raw := `&lt;button onclick="x"&gt;Accessibility Options&lt;/button&gt;<nav>Navigation Menu</nav><main><p>Educational qualification: Diploma in Engineering</p><table><tr><td>Total vacancies</td><td>120</td></tr><tr><td>Last date for receipt of applications</td><td>31 December 2026</td></tr></table><p>Experience: No experience required</p></main>`
	s := v74Clean(raw)
	if strings.Contains(s, "onclick") || strings.Contains(s, "Navigation Menu") {
		t.Fatal(s)
	}
	d := CareerDetailsV5{}
	v74Fields(s, &d)
	if d.Vacancies != "120" || d.End != "2026-12-31" || d.Qualification != "Diploma in Engineering" || d.Experience != "No experience required" {
		t.Fatalf("%+v", d)
	}
}
func TestV74NoExamDate(t *testing.T) {
	d := CareerDetailsV5{}
	v74Fields("Examination date: 31 December 2026\nApplication start date: 1 December 2026", &d)
	if d.End != "" {
		t.Fatal(d)
	}
}
func TestV74Unknown(t *testing.T) {
	d := CareerDetailsV5{}
	v74Fields("Welcome to our website", &d)
	if d.End != "" || d.Vacancies != "" || d.Experience != "" {
		t.Fatal(d)
	}
}

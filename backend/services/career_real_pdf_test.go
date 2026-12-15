package services

import "testing"

func TestRealNavyPDF(t *testing.T) {
	raw := `Date of Opening - 18 Dec 2026          Last Date for Online Application - 11 Jan 2027`

	d := careerDetailsFromText(raw)

	if d.Start != "2026-12-18" ||
		d.End != "2027-01-11" {
		t.Fatalf("Incorrect dates: %s / %s", d.Start, d.End)
	}
}

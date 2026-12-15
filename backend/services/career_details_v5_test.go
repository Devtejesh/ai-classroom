package services

import "testing"

func TestV5ExplicitDetails(t *testing.T) {
	d := careerDetailsFromText("Application start date: 15 December 2026\nApplication deadline: 05/01/2027\nExperience: 0-1 year\nQualification: B.Tech\nTotal vacancies: 12\nSalary: INR 30000 per month\nLast date of examination: 01/01/2028")
	if d.Start != "2026-12-15" || d.End != "2027-01-05" || d.Experience != "0-1 year" || d.Vacancies != "12" {
		t.Fatalf("unexpected details %#v", d)
	}
}
func TestV5NoInventedDates(t *testing.T) {
	d := careerDetailsFromText("Company founded 15 December 2026\nLast date of examination: 05/01/2027\nExperience matters to our customers")
	if d.Start != "" || d.End != "" || d.Posted != "" {
		t.Fatalf("unexpected date %#v", d)
	}
}
func TestV5StructuredJobPosting(t *testing.T) {
	d := careerDetailsFromHTML(`<script type="application/ld+json">{"@type":"JobPosting","datePosted":"2026-12-15","validThrough":"2027-01-05T00:00:00","experienceRequirements":"0-1 year"}</script><a href="/notice.pdf">Recruitment notification</a><a href="/apply/12">Apply now</a><a href="https://fake.example/other.pdf">Recruitment notification</a>`, "https://official.example/job/12", "official.example")
	if d.Posted != "2026-12-15" || d.End != "2027-01-05" || d.Start != "" || d.PDF != "https://official.example/notice.pdf" || d.Apply != "https://official.example/apply/12" {
		t.Fatalf("unexpected %#v", d)
	}
}
func TestV5AmbiguousPDF(t *testing.T) {
	d := careerDetailsFromHTML(`<a href="/notice1.pdf">Recruitment notification</a><a href="/notice2.pdf">Recruitment notification</a>`, "https://official.example/job/12", "official.example")
	if d.PDF != "" {
		t.Fatal("ambiguous PDF selected")
	}
}
func TestV5PDFPath(t *testing.T) {
	if !pdfPath("https://official.example/notice.PDF?x=1") || pdfPath("https://official.example/page?pdf=1") {
		t.Fatal("incorrect PDF path")
	}
}
func TestV5InvalidDate(t *testing.T) {
	if normalizeCareerDate("31/02/2027") != "" || normalizeCareerDate("01/02/2027") != "2027-02-01" {
		t.Fatal("unexpected date")
	}
}
func TestV5BoundedPDFOutput(t *testing.T) {
	var b boundedDetailOutput
	if _, e := b.Write(make([]byte, (512<<10)+1)); e == nil {
		t.Fatal("unbounded output")
	}
}

func TestV51DateFormats(t *testing.T) {
	cases := []struct {
		text, start, end string
	}{
		{
			"Last Date: 30/12/2026",
			"", "2026-12-30",
		},
		{
			"Applications open on 15 December 2026",
			"2026-12-15", "",
		},
		{
			"Apply before December 30, 2026",
			"", "2026-12-30",
		},
		{
			"Registration: 15/12/2026 to 30/12/2026",
			"2026-12-15", "2026-12-30",
		},
		{
			"| Application start date | 15/12/2026 |\n| Application deadline | 30/12/2026 |",
			"2026-12-15", "2026-12-30",
		},
		{
			"Company established on 15 December 2026",
			"", "",
		},
	}

	for _, c := range cases {
		d := careerDetailsFromText(c.text)
		if d.Start != c.start || d.End != c.end {
			t.Fatalf("Input: %q, expected %s/%s, got %s/%s",
				c.text, c.start, c.end, d.Start, d.End)
		}
	}
}

func TestV51HTMLCleaning(t *testing.T) {
	raw := `<html>
    <header>Cookie preferences</header>
    <nav>Employee Login</nav>
    <script>Unwanted JavaScript</script>
    <section>
    <p>Application start date: 15 December 2026</p>
    <p>Application deadline: 30 December 2026</p>
    <p>Qualification: B.Tech</p>
    </section>
    <footer>Copyright information</footer>
    </html>`

	d := careerDetailsFromHTML(
		raw,
		"https://official.example/job/12",
		"official.example",
	)

	if d.Start != "2026-12-15" ||
		d.End != "2026-12-30" ||
		d.Qualification != "B.Tech" {
		t.Fatalf("Unexpected details: %#v", d)
	}

	if d.Description != "Application start date: 15 December 2026 Application deadline: 30 December 2026 Qualification: B.Tech" {
		t.Fatalf("Unexpected content: %s", d.Description)
	}
}

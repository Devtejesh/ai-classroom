package services

import "testing"

func TestCareerV52ExtraFields(t *testing.T) {
	d := careerDetailsFromText(
		"Qualifications\nBachelor's degree\n" +
			"Required experience\n2 years\n" +
			"Start date for online registration: 18 Dec 2026\n" +
			"Last date for receipt of applications: 11 Jan 2027",
	)

	if d.Qualification != "Bachelor's degree" ||
		d.Experience != "2 years" ||
		d.Start != "2026-12-18" ||
		d.End != "2027-01-11" {
		t.Fatalf("unexpected details: %+v", d)
	}
}

func TestCareerV52StructuredFields(t *testing.T) {
	raw := `<script type="application/ld+json">
    {
      "@type":"JobPosting",
      "datePosted":"2026-12-15",
      "validThrough":"2027-01-15",
      "jobLocation":{
        "address":{
          "addressLocality":"Hyderabad",
          "addressCountry":"IN"
        }
      },
      "baseSalary":{
        "currency":"INR",
        "value":{
          "minValue":500000,
          "maxValue":800000,
          "unitText":"YEAR"
        }
      },
      "totalJobOpenings":5
    }
    </script>`

	d := careerDetailsFromHTML(
		raw,
		"https://example.com/job",
		"example.com",
	)

	if d.Location != "Hyderabad, IN" ||
		d.Salary != "INR 500000 - 800000 / year" ||
		d.Vacancies != "5" ||
		d.End != "2027-01-15" {
		t.Fatalf("unexpected details: %+v", d)
	}
}

func TestCareerV52NoInventedDates(t *testing.T) {
	d := careerDetailsFromText(
		"Software Engineer\nExperience: 2 years\n" +
			"Interview date: 20 Dec 2026",
	)

	if d.Start != "" || d.End != "" {
		t.Fatalf("unexpected application date: %+v", d)
	}
}

package services

import "strings"

// Candidate public HTML endpoints; a directory is not a confirmed vacancy.
// Existing hybrid collector checks robots.txt, HTTPS and same-domain redirects.
func expandedCareerSources() []hybridSource {
	type entry struct{ id, name, endpoint, category, domain string }
	entries := []entry{
		{"deloitte-direct", "Deloitte", "https://southasiacareers.deloitte.com/go/Deloitte-India/718244/", "MNC Jobs", "deloitte.com"},
		{"cognizant-direct", "Cognizant", "https://careers.cognizant.com/india-en/jobs", "MNC Jobs", "cognizant.com"},
		{"infosys-direct", "Infosys", "https://career.infosys.com/joblist?countrycode=IN&type=ALL", "MNC Jobs", "infosys.com"},
		{"wipro-direct", "Wipro", "https://careers.wipro.com/go/India/9649255/", "MNC Jobs", "wipro.com"},
		{"accenture-direct", "Accenture", "https://www.accenture.com/in-en/careers/jobsearch", "MNC Jobs", "accenture.com"},
		{"capgemini-direct", "Capgemini", "https://careers.capgemini.com/search/", "MNC Jobs", "capgemini.com"},
		{"tcs-direct", "TCS", "https://www.tcs.com/careers/india", "MNC Jobs", "tcs.com"},
		{"ssc-direct", "SSC", "https://ssc.gov.in/", "Government Jobs", "ssc.gov.in"},
		{"sbi-direct", "SBI", "https://sbi.bank.in/web/careers/Current-openings", "Government Jobs", "sbi.bank.in"},
		{"ibps-direct", "IBPS / RRB banking", "https://www.ibps.in/recruitment/", "Government Jobs", "ibps.in"},
		{"lic-direct", "LIC", "https://licindia.in/careers", "Government Jobs", "licindia.in"},
		{"apgb-direct", "Andhra Pradesh Grameena Bank", "https://apgb.bank.in/notifications", "Government Jobs", "apgb.bank.in"},
		{"railway-direct", "Railway Recruitment Board", "https://www.rrbcdg.gov.in/", "Government Jobs", "rrbcdg.gov.in"},
		{"navy-direct", "Indian Navy", "https://www.joinindiannavy.gov.in/", "Government Jobs", "joinindiannavy.gov.in"},
		{"army-direct", "Indian Army", "https://joinindianarmy.nic.in/", "Government Jobs", "joinindianarmy.nic.in"},
		{"upsc-direct", "UPSC", "https://www.upsc.gov.in/advertisements/", "Government Jobs", "upsc.gov.in"},
		{"nsp-direct", "National Scholarship Portal", "https://scholarships.gov.in/", "Scholarships", "scholarships.gov.in"},
		{"ugc-direct", "UGC scholarship schemes", "https://www.ugc.gov.in/Home/student_Corner", "Scholarships", "ugc.gov.in"},
		{"aicte-scholarship", "AICTE scholarships", "https://www.aicte-india.org/", "Scholarships", "aicte-india.org"},
		{"nats-direct", "NATS", "https://nats.education.gov.in/", "Apprenticeships", "nats.education.gov.in"},
		{"naps-direct", "Apprenticeship India", "https://www.apprenticeshipindia.gov.in/", "Apprenticeships", "apprenticeshipindia.gov.in"},
		{"iocl-apprentice", "IndianOil apprenticeships", "https://iocl.com/apprenticeships", "Apprenticeships", "iocl.com"},
		{"bhel-apprentice", "BHEL Trichy apprenticeships", "https://trichy.bhel.com/tms/app_pro/index.jsp", "Apprenticeships", "bhel.com"},
		{"ongc-apprentice", "ONGC apprenticeships", "https://www.ongcindia.com/web/eng/career/recruitment-notice", "Apprenticeships", "ongcindia.com"},
		{"rinl-apprentice", "RINL / Vizag Steel", "https://www.vizagsteel.com/code/tenders/viewjobads.asp", "Apprenticeships", "vizagsteel.com"},
		{"sail-apprentice", "SAIL apprenticeships", "https://sailcareers.com/", "Apprenticeships", "sailcareers.com"},
		{"drdo-intern", "DRDO internships", "https://www.drdo.gov.in/drdo/offerings/vacancies", "Internships", "drdo.gov.in"},
		{"niti-intern", "NITI Aayog internships", "https://internship.aicte-india.org/dashboards/niti", "Internships", "internship.aicte-india.org"},
		{"aicte-intern", "AICTE internships", "https://internship.aicte-india.org/", "Internships", "internship.aicte-india.org"},
		{"rbi-intern", "RBI internships", "https://www.rbi.org.in/scripts/Bs_viewcontent.aspx?Id=3496", "Internships", "rbi.org.in"},
	}
	out := make([]hybridSource, 0, len(entries))
	for _, e := range entries {
		levels := higherLevels
		if e.category == "Scholarships" {
			levels = allLevels
		}
		out = append(out, hybridSource{careerSource(e.id, e.name, e.endpoint, e.category, "India", e.domain, "", "Official directory; collected links require verification of dates and eligibility.", levels), e.endpoint, "expanded"})
	}
	return append(out, internshipSources()...)
}

func legacyDirectSource(id string) bool {
	switch id {
	case "tcs", "infosys", "wipro", "ssc", "ibps", "rrb", "upsc", "isro", "nsp", "nats", "naps", "aicte":
		return true
	}
	return false
}

// Only job-specific links for MNC records; do not promote generic career pages.
func expandedRelevant(category, title, link string) bool {
	t := strings.ToLower(title)
	l := strings.ToLower(link)
	contains := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(t, w) {
				return true
			}
		}
		return false
	}
	if contains("result declared", "admit card", "answer key", "shortlisted", "merit list", "selected candidates", "interview schedule", "call letter", "final result", "provisional selection",
		"gazette notification",
		"amalgamation",
		"empanelment of audit firms",
		"online written test",
		"examination schedule",
		"examination timetable",
		"exam city intimation") {
		return false
	}
	switch category {
	case "MNC Jobs":
		if contains("search jobs", "view jobs", "all jobs", "explore jobs", "job search", "career opportunities", "privacy", "job alert", "apply now", "read more") {
			return false
		}
		return (strings.Contains(l, "/job/") || strings.Contains(l, "/jobdetails/") || strings.Contains(l, "/job-detail/") || strings.Contains(l, "/jobs/") || strings.Contains(l, "jobid=") || strings.Contains(l, "job_id=")) && contains("engineer", "developer", "analyst", "associate", "consultant", "trainee", "specialist", "manager", "executive", "architect", "administrator", "designer", "intern", "officer", "scientist", "tester", "recruiter", "accountant", "support", "graduate", "assistant")
	case "Scholarships":
		return contains("scholarship", "fellowship") && contains("application", "notification", "invited", "apply", "registration", "deadline", "announcement")
	case "Apprenticeships":
		return contains("apprentice") && contains("notification", "engagement", "recruitment", "application", "advertisement", "invited", "apply", "training")
	case "Internships":
		if internshipPosting(title, link) {
			return true
		}
		return contains("internship", "paid intern") && contains("application", "invite", "notification", "scheme", "programme", "program", "apply", "opportunity")
	default:
		return contains("recruitment", "vacanc", "applications invited", "inviting applications", "advertisement", "employment notice", "engagement", "notification", "agniveer")
	}
}

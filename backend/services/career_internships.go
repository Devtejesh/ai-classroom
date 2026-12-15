package services

import (
	"net/url"
	"regexp"
	"strings"
)

// Employer-owned portal candidates. These are directories, not assertions of vacancies.
// The existing collector discovers advertised RSS and honors robots/HTTPS checks.
func internshipSources() []hybridSource {
	entries := []struct{ id, name, endpoint, domain string }{
		{"openai", "OpenAI", "https://openai.com/careers/emerging-talent/", "openai.com"},
		{"nvidia", "NVIDIA", "https://www.nvidia.com/en-us/about-nvidia/careers/university-recruiting/", "nvidia.com"},
		{"apple", "Apple", "https://jobs.apple.com/en-in/search?team=stages-STDNT-INTRN", "jobs.apple.com"},
		{"microsoft", "Microsoft", "https://careers.microsoft.com/v2/global/en/universityinternship", "careers.microsoft.com"},
		{"amazon", "Amazon", "https://www.amazon.jobs/teams/internships-for-students", "amazon.jobs"},
		{"infosys", "Infosys", "https://www.infosys.com/careers/internships.html", "infosys.com"},
		{"wipro", "Wipro", "https://careers.wipro.com/", "wipro.com"},
		{"tcs", "TCS", "https://www.tcs.com/careers", "tcs.com"},
		{"cognizant", "Cognizant", "https://careers.cognizant.com/", "cognizant.com"},
		{"capgemini", "Capgemini", "https://careers.capgemini.com/search/", "capgemini.com"},
		{"deloitte", "Deloitte", "https://southasiacareers.deloitte.com/", "deloitte.com"},
		{"accenture", "Accenture", "https://www.accenture.com/in-en/careers", "accenture.com"},
		{"google", "Google", "https://www.google.com/about/careers/applications/", "google.com"},
		{"meta", "Meta", "https://www.metacareers.com/", "metacareers.com"},
		{"anthropic", "Anthropic", "https://www.anthropic.com/careers", "anthropic.com"},
		{"deepmind", "Google DeepMind", "https://deepmind.google/careers/", "deepmind.google"},
		{"adobe", "Adobe", "https://careers.adobe.com/", "adobe.com"},
		{"oracle", "Oracle", "https://www.oracle.com/careers/", "oracle.com"},
		{"salesforce", "Salesforce", "https://careers.salesforce.com/", "salesforce.com"},
		{"sap", "SAP", "https://jobs.sap.com/", "sap.com"},
		{"ibm", "IBM", "https://www.ibm.com/careers", "ibm.com"},
		{"intel", "Intel", "https://jobs.intel.com/", "intel.com"},
		{"amd", "AMD", "https://careers.amd.com/", "amd.com"},
		{"qualcomm", "Qualcomm", "https://www.qualcomm.com/company/careers", "qualcomm.com"},
		{"samsung", "Samsung", "https://www.samsung.com/in/about-us/careers/", "samsung.com"},
		{"ey", "EY", "https://careers.ey.com/", "ey.com"},
		{"pwc", "PwC", "https://www.pwc.com/gx/en/careers.html", "pwc.com"},
		{"kpmg", "KPMG", "https://kpmg.com/", "kpmg.com"},
		{"jpmorgan", "JPMorgan Chase", "https://careers.jpmorgan.com/", "jpmorgan.com"},
		{"goldmansachs", "Goldman Sachs", "https://www.goldmansachs.com/careers/", "goldmansachs.com"},
		{"morganstanley", "Morgan Stanley", "https://www.morganstanley.com/people-opportunities", "morganstanley.com"},
		{"siemens", "Siemens", "https://jobs.siemens.com/", "siemens.com"},
		{"bosch", "Bosch", "https://www.bosch.com/careers/", "bosch.com"},
		{"tatasteel", "Tata Steel", "https://www.tatasteel.com/careers/", "tatasteel.com"},
		{"lt", "Larsen & Toubro", "https://www.larsentoubro.com/corporate/careers/", "larsentoubro.com"},
		{"cisco", "Cisco", "https://jobs.cisco.com/", "cisco.com"},
		{"dell", "Dell", "https://jobs.dell.com/", "dell.com"},
		{"hp", "HP", "https://jobs.hp.com/", "hp.com"},
		{"uber", "Uber", "https://www.uber.com/us/en/careers/", "uber.com"},
		{"servicenow", "ServiceNow", "https://careers.servicenow.com/", "servicenow.com"},
	}
	out := make([]hybridSource, 0, len(entries))
	for _, e := range entries {
		s := careerSource("intern-"+e.id, e.name+" Internships", e.endpoint, "Internships", "International", e.domain, "intern internship student university undergraduate graduate internship open position apply job posting", "Official employer portal. Check academic year, graduation eligibility, location, stipend and application dates per vacancy.", higherLevels)
		out = append(out, hybridSource{s, e.endpoint, "expanded"})
	}
	return out
}

var internTitle = regexp.MustCompile(`(?i)\b(intern|internship|internships|co-op|coop)\b`)
var internPostingID = regexp.MustCompile(`(?i)(?:[0-9]{5,}|JR[0-9]+|R[0-9]{4,})`)

func internshipPosting(title, link string) bool {
	if !internTitle.MatchString(title) {
		return false
	}
	t := strings.ToLower(strings.TrimSpace(title))
	for _, w := range []string{"search jobs", "all internships", "internship program overview", "internship programmes", "university recruiting", "emerging talent community", "internship eligibility", "explore internships", "view internships", "internship opportunities", "internships for students", "internship faq", "internship programs", "join our talent"} {
		if strings.Contains(t, w) {
			return false
		}
	}
	u, e := url.Parse(link)
	if e != nil {
		return false
	}
	p := strings.ToLower(u.Path)
	q := u.Query()
	if strings.Contains(p, "/search") || strings.Contains(p, "/emerging-talent/") || strings.Contains(p, "/university-recruiting/") {
		return false
	}
	if strings.Contains(p, "/job/") || strings.Contains(p, "/jobdetails/") || strings.Contains(p, "/job-detail/") || strings.Contains(p, "/job-details/") || strings.Contains(p, "/career/job/") || strings.Contains(p, "/careers/role/") {
		return len(strings.Trim(p, "/")) > 8
	}
	if strings.Contains(p, "/jobs/") || strings.Contains(p, "/careers/") || strings.Contains(p, "/details/") {
		return internPostingID.MatchString(p) || internTitle.MatchString(strings.Trim(p, "/")) && strings.Count(strings.Trim(p, "/"), "/") >= 2
	}
	for _, k := range []string{"jobId", "jobid", "job_id", "gh_jid", "requisitionId"} {
		if q.Get(k) != "" {
			return true
		}
	}
	return false
}

// Alternate internship and general discovery slots without raising the daily budget.
func chooseCareerDiscovery(sources []CareerSource, day, daily, slot int) CareerSource {
	interns := []CareerSource{}
	general := []CareerSource{}
	for _, s := range sources {
		if strings.HasPrefix(s.ID, "intern-") {
			interns = append(interns, s)
		} else {
			general = append(general, s)
		}
	}
	n := day*daily + slot
	if len(interns) > 0 && (len(general) == 0 || n%2 == 0) {
		return interns[(n/2)%len(interns)]
	}
	if len(general) > 0 {
		return general[(n/2)%len(general)]
	}
	return sources[n%len(sources)]
}

package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCareerOfficialURL(t *testing.T) {
	for _, s := range []string{"https://gov.uk.evil.test/a", "https://gov.uk@evil.test/a", "javascript:alert(1)", "http://gov.uk/a", "https://gov.uk:444/a"} {
		if CareerOfficialURL(s, "gov.uk") != "" {
			t.Fatal(s)
		}
	}
	if got := CareerOfficialURL("https://www.gov.uk/jobs?id=123&utm_source=x#top", "gov.uk"); got != "https://www.gov.uk/jobs?id=123" {
		t.Fatal(got)
	}
}
func TestCareerNoticeNoInventedFields(t *testing.T) {
	s := CareerSource{ID: "test", Domain: "gov.uk"}
	n, ok := CareerNoticeFromHit(s, careerHit{URL: "https://www.gov.uk/test", Title: "Notice", Description: "Read the notification"}, time.Now())
	if !ok || n.Eligibility != "" || n.Deadline != "" || n.HowToApply != "" {
		t.Fatal(n)
	}
	n, ok = CareerNoticeFromHit(s, careerHit{URL: "https://www.gov.uk/test", Title: "Notice", Markdown: "**Eligibility:** Graduate\n**Last date:** 15 January 2027\nHow to apply: Official portal"}, time.Now())
	if !ok || n.Eligibility != "Graduate" || n.Deadline != "15 January 2027" || n.HowToApply != "Official portal" {
		t.Fatal(n)
	}
}
func TestCareerCollectorMock(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("request authorization")
		}
		var p map[string]any
		if json.NewDecoder(r.Body).Decode(&p) != nil || p["limit"] != float64(5) {
			t.Error("request format")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"data":{"web":[{"url":"https://www.gov.uk/test","title":"Notice"},{"url":"https://www.gov.uk/test?utm_source=x","title":"Duplicate"},{"url":"https://evil.test","title":"Fake"}]}}`))
	}))
	defer server.Close()
	c := &CareerCollector{Key: "test-key", Client: server.Client(), Endpoint: server.URL, Now: time.Now}
	items, e := c.Search(context.Background(), CareerSource{ID: "test", Domain: "gov.uk", Query: "jobs"})
	if e != nil || len(items) != 1 || items[0].Title != "Notice" {
		t.Fatal(items, e)
	}
}

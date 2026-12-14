package services

import (
	"testing"
	"time"
)

func TestHybridRSS(t *testing.T) {
	s := hybridSources()[0]
	body := []byte(`<rss><channel><item><title>Recruitment for engineers</title><link>https://pib.gov.in/test</link></item><item><title>Recruitment for engineers</title><link>https://pib.gov.in/test</link></item><item><title>Recruitment outside domain</title><link>https://evil.example/test</link></item><item><title>Weather report today</title><link>https://pib.gov.in/weather</link></item></channel></rss>`)
	items, e := parseHybrid(s, body, time.Now())
	if e != nil || len(items) != 1 {
		t.Fatalf("items=%v error=%v", items, e)
	}
}
func TestHybridGCC(t *testing.T) {
	s := hybridSources()[2]
	items, e := parseHybrid(s, []byte(`<a href="/announcement/">Example opens <b>Global Capability Centre</b></a><a href="https://evil.example/">Global Capability Centre recruitment</a><a href="/about/">About us</a>`), time.Now())
	if e != nil || len(items) != 1 || items[0].Eligibility != "" || items[0].Deadline != "" {
		t.Fatalf("items=%v error=%v", items, e)
	}
}
func TestHybridHTML(t *testing.T) {
	s := hybridSources()[1]
	items, e := parseHybrid(s, []byte(`<a href="/notice.html">Recruitment to the post of Scientist</a>`), time.Now())
	if e != nil || len(items) != 1 {
		t.Fatalf("items=%v error=%v", items, e)
	}
}
func TestHybridInvalidRSS(t *testing.T) {
	_, e := parseHybrid(hybridSources()[0], []byte(`<html></html>`), time.Now())
	if e == nil {
		t.Fatal("expected invalid RSS error")
	}
}

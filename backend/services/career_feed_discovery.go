package services

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var feedLinkTag = regexp.MustCompile(`(?is)<link\b[^>]*>`)
var feedAttr = regexp.MustCompile(`(?i)\b([a-z][a-z0-9_-]*)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

func advertisedRSS(body []byte, s hybridSource) string {
	base, e := url.Parse(s.Endpoint)
	if e != nil {
		return ""
	}
	for _, tag := range feedLinkTag.FindAllString(string(body), -1) {
		a := map[string]string{}
		for _, m := range feedAttr.FindAllStringSubmatch(tag, -1) {
			v := m[2]
			if v == "" {
				v = m[3]
			}
			a[strings.ToLower(m[1])] = html.UnescapeString(v)
		}
		if !strings.EqualFold(a["type"], "application/rss+xml") || !strings.EqualFold(a["rel"], "alternate") {
			continue
		}
		u, e := url.Parse(a["href"])
		if e != nil || a["href"] == "" {
			continue
		}
		if link := CareerOfficialURL(base.ResolveReference(u).String(), s.Source.Domain); link != "" {
			return link
		}
	}
	return ""
}
func expandedFeed(ctx context.Context, client *http.Client, s hybridSource, body []byte) ([]CareerNotice, bool) {
	if s.Kind != "expanded" {
		return nil, false
	}
	link := advertisedRSS(body, s)
	if link == "" {
		return nil, false
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if e != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", "AIClassroomCareerHub/1.0 (public announcements)")
	res, e := client.Do(req)
	if e != nil {
		return nil, false
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, false
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (4<<20)+1))
	if e != nil || len(b) > 4<<20 {
		return nil, false
	}
	s.Kind = "expanded-rss"
	s.Endpoint = link
	items, e := parseHybrid(s, b, time.Now())
	return items, e == nil && len(items) > 0
}

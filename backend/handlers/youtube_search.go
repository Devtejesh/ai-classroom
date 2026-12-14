package handlers

import (
	"ai-classroom/backend/monitoring"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type youtubeVideo struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Channel   string `json:"channel"`
	Thumbnail string `json:"thumbnail"`
	Published string `json:"published"`
	Duration  string `json:"duration"`
	Views     string `json:"views"`
}
type youtubeResult struct {
	Videos []youtubeVideo `json:"videos"`
	Next   string         `json:"nextPageToken"`
}
type youtubeCacheEntry struct {
	Result  youtubeResult
	Expires time.Time
}

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// One bounded cache and request budget per backend process; Google enforces the project-wide quota.
func NewYouTubeSearchHandler() gin.HandlerFunc {
	client := &http.Client{
		Transport: monitoring.TracedTransport("YouTube.API"), Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var mu sync.Mutex
	cache := map[string]youtubeCacheEntry{}
	day := ""
	count := 0
	return func(c *gin.Context) {
		key := strings.TrimSpace(os.Getenv("YOUTUBE_API_KEY"))
		if key == "" {
			c.JSON(503, gin.H{"error": "YouTube search is not configured. You can still paste a video URL."})
			return
		}
		q := strings.TrimSpace(c.Query("q"))
		page := c.Query("pageToken")
		order := c.DefaultQuery("order", "relevance")
		duration := c.DefaultQuery("duration", "any")
		lang := c.Query("language")
		if q == "" || len(q) > 300 || len(page) > 512 || !youtubeOneOf(order, "relevance", "date", "viewCount", "rating") || !youtubeOneOf(duration, "any", "short", "medium", "long") || !youtubeOneOf(lang, "", "en", "te", "hi", "ta", "kn", "ml") {
			c.JSON(400, gin.H{"error": "Invalid search or filters."})
			return
		}
		params := url.Values{"part": {"snippet"}, "type": {"video"}, "videoEmbeddable": {"true"}, "videoSyndicated": {"true"}, "maxResults": {"12"}, "safeSearch": {"moderate"}, "q": {q}, "order": {order}, "videoDuration": {duration}}
		if page != "" {
			params.Set("pageToken", page)
		}
		if lang != "" {
			params.Set("relevanceLanguage", lang)
		}
		cacheKey := params.Encode()
		now := time.Now()
		mu.Lock()
		if entry, ok := cache[cacheKey]; ok && now.Before(entry.Expires) {
			mu.Unlock()
			c.JSON(200, entry.Result)
			return
		}
		// Conservative daily cap, reset in Pacific time where available.
		loc, err := time.LoadLocation("America/Los_Angeles")
		if err != nil {
			loc = time.UTC
		}
		today := now.In(loc).Format("2006-01-02")
		if day != today {
			day = today
			count = 0
		}
		if count >= 90 {
			mu.Unlock()
			c.JSON(429, gin.H{"error": "Daily search budget reached. Paste a video URL to continue learning."})
			return
		}
		count++
		mu.Unlock()
		request := func(endpoint string, p url.Values, dst any) bool {
			req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, "https://www.googleapis.com/youtube/v3/"+endpoint+"?"+p.Encode(), nil)
			if err != nil {
				return false
			}
			req.Header.Set("X-Goog-Api-Key", key)
			resp, err := client.Do(req)
			if err != nil {
				return false
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 {
				if resp.StatusCode == 403 || resp.StatusCode == 429 {
					c.JSON(429, gin.H{"error": "YouTube search quota or API configuration prevents this request."})
				}
				return false
			}
			return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(dst) == nil
		}
		var search struct {
			Next  string `json:"nextPageToken"`
			Items []struct {
				ID struct {
					VideoID string `json:"videoId"`
				} `json:"id"`
				Snippet struct {
					Title      string `json:"title"`
					Channel    string `json:"channelTitle"`
					Published  string `json:"publishedAt"`
					Thumbnails map[string]struct {
						URL string `json:"url"`
					} `json:"thumbnails"`
				} `json:"snippet"`
			} `json:"items"`
		}
		if !request("search", params, &search) {
			if !c.Writer.Written() {
				c.JSON(502, gin.H{"error": "YouTube search temporarily unavailable."})
			}
			return
		}
		result := youtubeResult{Videos: []youtubeVideo{}, Next: search.Next}
		ids := []string{}
		for _, item := range search.Items {
			id := item.ID.VideoID
			if !youtubeID.MatchString(id) {
				continue
			}
			s := item.Snippet
			thumb := s.Thumbnails["medium"].URL
			if thumb == "" {
				thumb = s.Thumbnails["default"].URL
			}
			result.Videos = append(result.Videos, youtubeVideo{ID: id, Title: html.UnescapeString(s.Title), Channel: html.UnescapeString(s.Channel), Thumbnail: thumb, Published: s.Published})
			ids = append(ids, id)
		}
		// Metadata is optional; search results remain usable when enrichment fails.
		if len(ids) > 0 {
			var details struct {
				Items []struct {
					ID      string `json:"id"`
					Content struct {
						Duration string `json:"duration"`
					} `json:"contentDetails"`
					Stats struct {
						Views string `json:"viewCount"`
					} `json:"statistics"`
				} `json:"items"`
			}
			// Avoid emitting an error response for optional enrichment.
			p := url.Values{"part": {"contentDetails,statistics"}, "id": {strings.Join(ids, ",")}}
			req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, "https://www.googleapis.com/youtube/v3/videos?"+p.Encode(), nil)
			if err == nil {
				req.Header.Set("X-Goog-Api-Key", key)
				if resp, err := client.Do(req); err == nil {
					if resp.StatusCode == 200 && json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&details) == nil {
						for i := range result.Videos {
							for _, d := range details.Items {
								if d.ID == result.Videos[i].ID {
									result.Videos[i].Duration = d.Content.Duration
									result.Videos[i].Views = d.Stats.Views
								}
							}
						}
					}
					resp.Body.Close()
				}
			}
		}
		mu.Lock()
		if len(cache) >= 256 {
			for k, e := range cache {
				if now.After(e.Expires) {
					delete(cache, k)
				}
			}
			if len(cache) >= 256 {
				for k := range cache {
					delete(cache, k)
					break
				}
			}
		}
		cache[cacheKey] = youtubeCacheEntry{result, now.Add(15 * time.Minute)}
		mu.Unlock()
		c.JSON(200, result)
	}
}
func youtubeOneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}

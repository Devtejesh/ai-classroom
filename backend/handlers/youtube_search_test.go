package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestYouTubeSearchMissingKey(t *testing.T) {
	t.Setenv("YOUTUBE_API_KEY", "")
	r := gin.New()
	r.GET("/search", NewYouTubeSearchHandler())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/search?q=go", nil))
	if w.Code != 503 {
		t.Fatalf("expected 503, got %d", w.Code)
	}
}
func TestYouTubeSearchInvalidFilters(t *testing.T) {
	t.Setenv("YOUTUBE_API_KEY", "test-not-a-real-key")
	r := gin.New()
	r.GET("/search", NewYouTubeSearchHandler())
	for _, path := range []string{"/search", "/search?q=go&duration=invalid", "/search?q=go&order=invalid", "/search?q=go&language=invalid"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Errorf("%s: expected 400, got %d", path, w.Code)
		}
	}
}

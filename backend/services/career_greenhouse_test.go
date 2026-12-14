package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGreenhouseIndiaLocation(t *testing.T) {
	cases := map[string]bool{
		"Bengaluru":        true,
		"Gurugram":         true,
		"Hyderabad, India": true,
		"Remote - India":   true,
		"New York":         false,
		"London":           false,
		"":                 false,
	}

	for location, expected := range cases {
		if got := isIndiaJob(location); got != expected {
			t.Errorf("location %q: got %v, want %v",
				location, got, expected)
		}
	}
}

func TestGreenhouseFetchJobs(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{
				"jobs": [
					{
						"id": 1,
						"title": "Software Engineer",
						"absolute_url": "https://mongodb.com/careers/1",
						"location": {"name": "Bengaluru"}
					},
					{
						"id": 2,
						"title": "Backend Engineer",
						"absolute_url": "https://mongodb.com/careers/2",
						"location": {"name": "London"}
					},
					{
						"id": 1,
						"title": "Software Engineer",
						"absolute_url": "https://mongodb.com/careers/1",
						"location": {"name": "Bengaluru"}
					},
					{
						"id": 3,
						"title": "Invalid Job",
						"absolute_url": "https://fake.example/job",
						"location": {"name": "India"}
					}
				]
			}`))
		}),
	)
	defer server.Close()

	source := CareerSource{
		ID:     "mongodb",
		Name:   "MongoDB",
		Domain: "mongodb.com",
	}

	jobs, err := FetchGreenhouseJobs(
		context.Background(),
		server.Client(),
		server.URL,
		source,
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(jobs) != 1 {
		t.Fatalf("expected 1 valid job, got %d", len(jobs))
	}

	if jobs[0].Title != "Software Engineer" {
		t.Fatal("incorrect job title")
	}
}

func TestGreenhouseHTTPError(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}),
	)
	defer server.Close()

	_, err := FetchGreenhouseJobs(
		context.Background(),
		server.Client(),
		server.URL,
		CareerSource{},
		time.Now(),
	)

	if err == nil {
		t.Fatal("expected HTTP error")
	}
}

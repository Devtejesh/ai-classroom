package services

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestGreenhouseLiveMongoDB(t *testing.T) {
	if os.Getenv("CAREER_LIVE_TEST") != "1" {
		t.Skip("Live API test disabled")
	}

	source := CareerSource{
		ID:     "mongodb",
		Name:   "MongoDB",
		Domain: "mongodb.com",
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	jobs, err := FetchGreenhouseJobs(
		context.Background(),
		client,
		"https://boards-api.greenhouse.io/v1/boards/mongodb/jobs",
		source,
		time.Now(),
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("India jobs retrieved: %d", len(jobs))

	for i, job := range jobs {
		if i >= 5 {
			break
		}
		t.Logf("%s | %s", job.Title, job.URL)
	}
}

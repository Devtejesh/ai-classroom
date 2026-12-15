package services

import (
	"ai-classroom/backend/monitoring"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"time"
)

type greenhouseJob struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Content     string `json:"content"`
	AbsoluteURL string `json:"absolute_url"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
}

type greenhouseResponse struct {
	Jobs []greenhouseJob `json:"jobs"`
}

func isIndiaJob(location string) bool {
	location = strings.ToLower(location)

	locations := []string{
		"india", "hyderabad", "bangalore",
		"bengaluru", "mumbai", "pune",
		"chennai", "delhi", "gurgaon",
		"gurugram", "noida", "kolkata",
		"ahmedabad", "kochi", "coimbatore",
		"visakhapatnam", "vadodara",
		"thiruvananthapuram", "trivandrum",
	}

	for _, city := range locations {
		if strings.Contains(location, city) {
			return true
		}
	}

	return false
}

func FetchGreenhouseJobs(
	ctx context.Context,
	client *http.Client,
	endpoint string,
	source CareerSource,
	now time.Time,
) ([]CareerNotice, error) {
	ctx, span := monitoring.StartSpan(ctx, "Career.FetchGreenhouseJobs")
	defer span.End()

	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, endpoint, nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("job API request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("job API HTTP %d", res.StatusCode)
	}

	var data greenhouseResponse

	err = json.NewDecoder(
		io.LimitReader(res.Body, 32<<20),
	).Decode(&data)

	if err != nil {
		return nil, fmt.Errorf("invalid job API response: %w", err)
	}

	notices := make([]CareerNotice, 0)
	seen := make(map[string]bool)

	for _, job := range data.Jobs {
		if source.Country != "International" && !isIndiaJob(job.Location.Name) {
			continue
		}

		link := publicBoardJobURL(
			job.AbsoluteURL, source,
		)

		title := careerClip(job.Title, 240)

		if link == "" || title == "" || seen[link] {
			continue
		}

		seen[link] = true
		description, eligibility := jobContent(job.Content)

		details := careerDetailsFromHTML(
			html.UnescapeString(job.Content),
			link,
			source.Domain,
		)

		details.Location = job.Location.Name
		details.Apply = link

		notices = append(notices, CareerNotice{
			Details:  &details,
			URL:      link,
			SourceID: source.ID,
			Title:    title,
			Description: careerClip(
				"Company: "+source.Name+
					" | Location: "+job.Location.Name+" | "+description, 700,
			),
			Eligibility: eligibility,
			HowToApply:  "Apply through the official job link.",
			CheckedAt:   now.UTC(),
		})
	}

	return notices, nil
}

package services

import (
	"ai-classroom/backend/monitoring"
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"
)

func CollectPublicAPIJobs(ctx context.Context, db *sql.DB) error {
	ctx, span := monitoring.StartSpan(ctx, "Career.CollectPublicAPIJobs")
	defer span.End()

	client := &http.Client{
		Transport: monitoring.TracedTransport("Greenhouse.FetchJobs"),
		Timeout:   30 * time.Second,
	}

	for _, source := range CareerSources() {
		board := publicBoardToken(source.ID)
		if board == "" {
			continue
		}
		reserved, release, reserveErr := reserveCareerBoardV52(ctx, db, source.ID)
		if reserveErr != nil {
			log.Printf("Career Hub: board reservation failed source=%s", source.ID)
			continue
		}
		if !reserved {
			continue
		}

		jobs, err := FetchGreenhouseJobs(
			ctx,
			client,
			"https://boards-api.greenhouse.io/v1/boards/"+board+"/jobs?content=true",
			source,
			time.Now(),
		)

		if err != nil {
			release()
			log.Printf("Career Hub: board %s failed: %v", source.ID, err)
			continue
		}

		storeCtx, storeCancel := context.WithTimeout(ctx, 90*time.Second)
		storeErr := StoreCareerNotices(storeCtx, db, jobs)
		if storeErr != nil && storeCtx.Err() == nil {
			select {
			case <-storeCtx.Done():
			case <-time.After(2 * time.Second):
				storeErr = StoreCareerNotices(storeCtx, db, jobs)
			}
		}
		storeCancel()

		if err := storeErr; err != nil {
			release()
			log.Printf("Career Hub: storage failed source=%s error=%v", source.ID, err)
			continue
		}

		log.Printf(
			"Career Hub: provider=greenhouse source=%s stored=%d",
			source.ID,
			len(jobs),
		)
	}

	return nil
}

func StartPublicAPICollector(db *sql.DB) {
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()

		for {
			ctx, cancel := context.WithTimeout(
				context.Background(), 10*time.Minute,
			)

			if err := CollectPublicAPIJobs(ctx, db); err != nil {
				log.Printf("Career Hub: public API collection failed: %v", err)
			}

			cancel()
			<-ticker.C
		}
	}()
}

package services

import (
	"ai-classroom/backend/monitoring"
	"context"
	"database/sql"
	"fmt"
)

func StoreCareerNotices(
	ctx context.Context,
	db *sql.DB,
	notices []CareerNotice,
) error {
	ctx, span := monitoring.StartSpan(ctx, "Career.StoreNotices")
	defer span.End()

	if len(notices) == 0 {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, n := range notices {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO career_hub_notices (
				url, source_id, title, description,
				eligibility, deadline, how_to_apply, checked_at
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			ON CONFLICT (url) DO UPDATE SET
				source_id = EXCLUDED.source_id,
				title = EXCLUDED.title,
				description = EXCLUDED.description,
				eligibility = EXCLUDED.eligibility,
				deadline = EXCLUDED.deadline,
				how_to_apply = EXCLUDED.how_to_apply,
				checked_at = EXCLUDED.checked_at
		`,
			n.URL, n.SourceID, n.Title,
			n.Description, n.Eligibility,
			n.Deadline, n.HowToApply, n.CheckedAt,
		)

		if err != nil {
			return fmt.Errorf("career notice storage failed: %w", err)
		}
	}

	return tx.Commit()
}

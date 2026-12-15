package services

import (
	"ai-classroom/backend/monitoring"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

const careerBatchSize = 100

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

	unique := make([]CareerNotice, 0, len(notices))
	seen := make(map[string]bool)

	for _, n := range notices {
		if n.URL == "" || seen[n.URL] {
			continue
		}
		seen[n.URL] = true
		unique = append(unique, n)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for start := 0; start < len(unique); start += careerBatchSize {
		end := start + careerBatchSize
		if end > len(unique) {
			end = len(unique)
		}

		batch := unique[start:end]

		if err := storeNoticeBatch(ctx, tx, batch); err != nil {
			return err
		}

		if err := storeDetailBatch(ctx, tx, batch); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func storeNoticeBatch(
	ctx context.Context,
	tx *sql.Tx,
	batch []CareerNotice,
) error {
	values := make([]string, 0, len(batch))
	args := make([]any, 0, len(batch)*8)

	for _, n := range batch {
		i := len(args)

		values = append(values, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			i+1, i+2, i+3, i+4,
			i+5, i+6, i+7, i+8,
		))

		args = append(args,
			n.URL, n.SourceID, n.Title,
			n.Description, n.Eligibility,
			n.Deadline, n.HowToApply, n.CheckedAt,
		)
	}

	query := `
        INSERT INTO career_hub_notices (
            url, source_id, title, description,
            eligibility, deadline, how_to_apply, checked_at
        ) VALUES ` + strings.Join(values, ",") + `
        ON CONFLICT (url) DO UPDATE SET
            source_id = EXCLUDED.source_id,
            title = EXCLUDED.title,
            description = EXCLUDED.description,
            eligibility = EXCLUDED.eligibility,
            deadline = EXCLUDED.deadline,
            how_to_apply = EXCLUDED.how_to_apply,
            checked_at = EXCLUDED.checked_at
    `

	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("career bulk notice storage failed: %w", err)
	}

	return nil
}

func storeDetailBatch(
	ctx context.Context,
	tx *sql.Tx,
	batch []CareerNotice,
) error {
	values := []string{}
	args := []any{}

	for _, n := range batch {
		if n.Details == nil {
			continue
		}

		raw, err := json.Marshal(n.Details)
		if err != nil {
			return err
		}

		i := len(args)

		values = append(values, fmt.Sprintf(
			"($%d,$%d::jsonb,'collected',NOW())",
			i+1, i+2,
		))

		args = append(args, n.URL, string(raw))
	}

	if len(values) == 0 {
		return nil
	}

	query := `
        INSERT INTO career_notice_details_v5
            (url, details, status, checked_at)
        VALUES ` + strings.Join(values, ",") + `
        ON CONFLICT (url) DO UPDATE SET
            details = career_notice_details_v5.details ||
            COALESCE(
                (SELECT jsonb_object_agg(key, value)
                 FROM jsonb_each(EXCLUDED.details)
                 WHERE value <> '""'::jsonb
                   AND value <> 'null'::jsonb),
                '{}'::jsonb
            ),
            status = 'collected',
            checked_at = NOW()
    `

	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("career bulk details storage failed: %w", err)
	}

	return nil
}

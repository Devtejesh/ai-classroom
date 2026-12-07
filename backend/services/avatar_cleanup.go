package services

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// Sweep abandoned/expired sessions even if a browser closes before joining.
// The worker's watchdog closes the actual room; this job removes transient context.
func StartAvatarSessionCleanup(ctx context.Context, db *sql.DB) {
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		sweep := func() {
			queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			_, err := db.ExecContext(queryCtx, `UPDATE avatar_sessions
                SET status=CASE WHEN report IS NOT NULL THEN 'completed' ELSE 'expired' END,
                    ended_at=NOW(), context='{}'::jsonb
                WHERE status='active' AND expires_at<=NOW()`)
			if err != nil && ctx.Err() == nil {
				slog.Warn("Avatar session expiry cleanup failed", "error", err)
			}
		}
		sweep()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sweep()
			}
		}
	}()
}

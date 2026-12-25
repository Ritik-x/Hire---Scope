package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SnapshotRepository struct {
	db *pgxpool.Pool
}

func NewSnapshotRepository(db *pgxpool.Pool) *SnapshotRepository {
	return &SnapshotRepository{db: db}
}

// RecordSuccessfulRun updates job statuses and records a daily snapshot.
// Call this only after a company's complete ingestion succeeds.
func (r *SnapshotRepository) RecordSuccessfulRun(
	ctx context.Context,
	companyID int64,
	startedAt time.Time,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin snapshot transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Jobs not seen during this successful run are no longer active.
	_, err = tx.Exec(ctx, `
		UPDATE jobs
		SET status = 'inactive',
		    updated_at = NOW()
		WHERE company_id = $1
		  AND last_seen_at < $2
		  AND status = 'active'
	`, companyID, startedAt)
	if err != nil {
		return fmt.Errorf("mark missing jobs inactive: %w", err)
	}

	// Replace today's job snapshot so repeated runs remain idempotent.
	_, err = tx.Exec(ctx, `
		DELETE FROM job_snapshots
		WHERE company_id = $1
		  AND snapshot_date = $2::date
	`, companyID, startedAt)
	if err != nil {
		return fmt.Errorf("clear previous job snapshot: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO job_snapshots (
			job_id,
			company_id,
			snapshot_date
		)
		SELECT
			id,
			company_id,
			$2::date
		FROM jobs
		WHERE company_id = $1
		  AND status = 'active'
	`, companyID, startedAt)
	if err != nil {
		return fmt.Errorf("insert job snapshots: %w", err)
	}

	// Record the company's active job count for this date.
	_, err = tx.Exec(ctx, `
		INSERT INTO company_hiring_snapshots (
			company_id,
			snapshot_date,
			open_jobs_count
		)
		SELECT
			$1,
			$2::date,
			COUNT(*)
		FROM jobs
		WHERE company_id = $1
		  AND status = 'active'
		GROUP BY company_id
		ON CONFLICT (company_id, snapshot_date)
		DO UPDATE SET
			open_jobs_count = EXCLUDED.open_jobs_count
	`, companyID, startedAt)
	if err != nil {
		return fmt.Errorf("save company hiring snapshot: %w", err)
	}

	return tx.Commit(ctx)
}

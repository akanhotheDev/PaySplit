package database

import (
	"context"
	"database/sql"
	"fmt"
)

type SplitRunRepository struct {
	db *sql.DB
}

func NewSplitRunRepository(db *sql.DB) *SplitRunRepository {
	return &SplitRunRepository{db: db}
}

// Reconcile recalculates a split run from its persisted transfer outcomes.
func (r *SplitRunRepository) Reconcile(
	ctx context.Context,
	userID string,
	splitRunID string,
) (SplitRun, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return SplitRun{}, fmt.Errorf("begin split reconciliation: %w", err)
	}
	defer tx.Rollback()

	var run SplitRun
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, salary_receipt_id,
		       salary_amount_kobo, allocated_amount_kobo,
		       remaining_amount_kobo, status
		FROM split_runs
		WHERE id = $1 AND user_id = $2
		FOR UPDATE
	`, splitRunID, userID).Scan(
		&run.ID,
		&run.UserID,
		&run.SalaryReceiptID,
		&run.SalaryAmountKobo,
		&run.AllocatedAmountKobo,
		&run.RemainingAmountKobo,
		&run.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return SplitRun{}, fmt.Errorf("split run not found")
		}
		return SplitRun{}, fmt.Errorf("load split run: %w", err)
	}

	var transferCount int
	var completedAmount int64
	var pendingCount, processingCount, unknownCount, failedCount int

	err = tx.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(amount_kobo) FILTER (WHERE status = 'completed'), 0),
			COUNT(*) FILTER (WHERE status = 'pending'),
			COUNT(*) FILTER (WHERE status = 'processing'),
			COUNT(*) FILTER (WHERE status = 'unknown'),
			COUNT(*) FILTER (WHERE status = 'failed')
		FROM transfers
		WHERE split_run_id = $1 AND user_id = $2
	`, splitRunID, userID).Scan(
		&transferCount,
		&completedAmount,
		&pendingCount,
		&processingCount,
		&unknownCount,
		&failedCount,
	)
	if err != nil {
		return SplitRun{}, fmt.Errorf("aggregate transfers: %w", err)
	}

	if completedAmount > run.SalaryAmountKobo {
		return SplitRun{}, fmt.Errorf(
			"completed transfers exceed salary amount",
		)
	}

	status := "pending"

	switch {
	case transferCount == 0:
		status = "pending"
	case unknownCount > 0:
		status = "reconciliation_required"
	case processingCount > 0:
		status = "reconciliation_required"
	case pendingCount > 0:
		status = "processing"
	case failedCount > 0:
		status = "failed"
	default:
		status = "completed"
	}

	run.AllocatedAmountKobo = completedAmount
	run.RemainingAmountKobo = run.SalaryAmountKobo - completedAmount
	run.Status = status

	_, err = tx.ExecContext(ctx, `
		UPDATE split_runs
		SET allocated_amount_kobo = $1,
		    remaining_amount_kobo = $2,
		    status = $3,
		    updated_at = NOW()
		WHERE id = $4 AND user_id = $5
	`,
		run.AllocatedAmountKobo,
		run.RemainingAmountKobo,
		run.Status,
		splitRunID,
		userID,
	)
	if err != nil {
		return SplitRun{}, fmt.Errorf("update split run: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return SplitRun{}, fmt.Errorf("commit split reconciliation: %w", err)
	}

	return run, nil
}

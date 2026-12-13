package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrSalaryReferenceConflict = errors.New(
	"provider reference already exists with different salary details",
)

type SalaryReceipt struct {
	ID                string
	UserID            string
	Provider          string
	ProviderReference string
	AmountKobo        int64
	Status            string
}

type SplitRun struct {
	ID                  string
	UserID              string
	SalaryReceiptID     string
	SalaryAmountKobo    int64
	AllocatedAmountKobo int64
	RemainingAmountKobo int64
	Status              string
}

type FinancialRepository struct {
	db *sql.DB
}

func NewFinancialRepository(db *sql.DB) *FinancialRepository {
	return &FinancialRepository{db: db}
}

// RecordSalaryReceipt stores an incoming salary event and creates its
// initial split run and salary-credit ledger entry exactly once.
func (r *FinancialRepository) RecordSalaryReceipt(
	ctx context.Context,
	receipt SalaryReceipt,
	splitRunID string,
	ledgerEntryID string,
) (SalaryReceipt, SplitRun, bool, error) {
	if receipt.AmountKobo <= 0 {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("salary amount must be positive")
	}
	if receipt.UserID == "" ||
		receipt.Provider == "" ||
		receipt.ProviderReference == "" ||
		receipt.ID == "" ||
		splitRunID == "" ||
		ledgerEntryID == "" {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("salary receipt and record IDs are required")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("begin salary receipt transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO salary_receipts (
			id, user_id, provider, provider_reference,
			amount_kobo, currency, status
		)
		VALUES ($1, $2, $3, $4, $5, 'NGN', 'received')
		ON CONFLICT (provider, provider_reference) DO NOTHING
	`,
		receipt.ID,
		receipt.UserID,
		receipt.Provider,
		receipt.ProviderReference,
		receipt.AmountKobo,
	)
	if err != nil {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("insert salary receipt: %w", err)
	}

	var stored SalaryReceipt
	err = tx.QueryRowContext(ctx, `
		SELECT id, user_id, provider, provider_reference,
		       amount_kobo, status
		FROM salary_receipts
		WHERE provider = $1 AND provider_reference = $2
		FOR UPDATE
	`,
		receipt.Provider,
		receipt.ProviderReference,
	).Scan(
		&stored.ID,
		&stored.UserID,
		&stored.Provider,
		&stored.ProviderReference,
		&stored.AmountKobo,
		&stored.Status,
	)
	if err != nil {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("load salary receipt: %w", err)
	}

	if stored.UserID != receipt.UserID ||
		stored.AmountKobo != receipt.AmountKobo {
		return SalaryReceipt{}, SplitRun{}, false,
			ErrSalaryReferenceConflict
	}

	var run SplitRun
	err = tx.QueryRowContext(ctx, `
		INSERT INTO split_runs (
			id, user_id, salary_receipt_id,
			salary_amount_kobo, allocated_amount_kobo,
			remaining_amount_kobo, status
		)
		VALUES ($1, $2, $3, $4, 0, $4, 'pending')
		ON CONFLICT (salary_receipt_id) DO NOTHING
		RETURNING id, user_id, salary_receipt_id,
		          salary_amount_kobo, allocated_amount_kobo,
		          remaining_amount_kobo, status
	`,
		splitRunID,
		stored.UserID,
		stored.ID,
		stored.AmountKobo,
	).Scan(
		&run.ID,
		&run.UserID,
		&run.SalaryReceiptID,
		&run.SalaryAmountKobo,
		&run.AllocatedAmountKobo,
		&run.RemainingAmountKobo,
		&run.Status,
	)

	created := err == nil

	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `
			SELECT id, user_id, salary_receipt_id,
			       salary_amount_kobo, allocated_amount_kobo,
			       remaining_amount_kobo, status
			FROM split_runs
			WHERE salary_receipt_id = $1
		`, stored.ID).Scan(
			&run.ID,
			&run.UserID,
			&run.SalaryReceiptID,
			&run.SalaryAmountKobo,
			&run.AllocatedAmountKobo,
			&run.RemainingAmountKobo,
			&run.Status,
		)
	}

	if err != nil {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("create or load split run: %w", err)
	}

	if created {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO ledger_entries (
				id, user_id, split_run_id, transfer_id,
				entry_type, amount_kobo, currency, description
			)
			VALUES ($1, $2, $3, NULL, 'salary_credit', $4, 'NGN',
			        'Incoming salary received')
		`,
			ledgerEntryID,
			stored.UserID,
			run.ID,
			stored.AmountKobo,
		)
		if err != nil {
			return SalaryReceipt{}, SplitRun{}, false,
				fmt.Errorf("create salary credit ledger entry: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return SalaryReceipt{}, SplitRun{}, false,
			fmt.Errorf("commit salary receipt: %w", err)
	}

	return stored, run, !created, nil
}

// SplitHistoryEntry represents a salary receipt and its associated split.
type SplitHistoryEntry struct {
	ReceiptID           string
	Provider            string
	AmountKobo          int64
	ReceiptStatus       string
	ReceivedAt          time.Time
	SplitRunID          string
	AllocatedAmountKobo int64
	RemainingAmountKobo int64
	SplitStatus         string
}

// ListSplitHistory returns the authenticated user's salary and split history.
func (r *FinancialRepository) ListSplitHistory(
	ctx context.Context,
	userID string,
) ([]SplitHistoryEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			sr.id,
			sr.provider,
			sr.amount_kobo,
			sr.status,
			sr.received_at,
			sp.id,
			sp.allocated_amount_kobo,
			sp.remaining_amount_kobo,
			sp.status
		FROM salary_receipts sr
		INNER JOIN split_runs sp
			ON sp.salary_receipt_id = sr.id
		WHERE sr.user_id = $1
		  AND sp.user_id = $1
		ORDER BY sr.received_at DESC
		LIMIT 100
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query split history: %w", err)
	}
	defer rows.Close()

	history := make([]SplitHistoryEntry, 0)

	for rows.Next() {
		var entry SplitHistoryEntry

		if err := rows.Scan(
			&entry.ReceiptID,
			&entry.Provider,
			&entry.AmountKobo,
			&entry.ReceiptStatus,
			&entry.ReceivedAt,
			&entry.SplitRunID,
			&entry.AllocatedAmountKobo,
			&entry.RemainingAmountKobo,
			&entry.SplitStatus,
		); err != nil {
			return nil, fmt.Errorf("scan split history: %w", err)
		}

		history = append(history, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate split history: %w", err)
	}

	return history, nil
}

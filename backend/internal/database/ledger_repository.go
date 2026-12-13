package database

import (
	"context"
	"database/sql"
	"fmt"
)

type LedgerEntry struct {
	ID          string
	UserID      string
	SplitRunID  string
	TransferID  sql.NullString
	EntryType   string
	AmountKobo  int64
	Description string
}

type LedgerRepository struct {
	db *sql.DB
}

func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

// RecordAllocationDebit records a debit once, and only for a completed transfer.
func (r *LedgerRepository) RecordAllocationDebit(
	ctx context.Context,
	entry LedgerEntry,
) (bool, error) {
	if entry.ID == "" ||
		entry.UserID == "" ||
		entry.SplitRunID == "" ||
		!entry.TransferID.Valid ||
		entry.TransferID.String == "" ||
		entry.AmountKobo <= 0 {
		return false, fmt.Errorf("valid allocation ledger details are required")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin ledger transaction: %w", err)
	}
	defer tx.Rollback()

	var transferAmount int64
	var transferUserID, transferSplitRunID, transferStatus string

	err = tx.QueryRowContext(ctx, `
		SELECT amount_kobo, user_id, split_run_id, status
		FROM transfers
		WHERE id = $1
		FOR UPDATE
	`, entry.TransferID.String).Scan(
		&transferAmount,
		&transferUserID,
		&transferSplitRunID,
		&transferStatus,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("transfer does not exist")
		}
		return false, fmt.Errorf("load transfer: %w", err)
	}

	if transferStatus != "completed" {
		return false, fmt.Errorf("cannot debit an incomplete transfer")
	}

	if transferUserID != entry.UserID ||
		transferSplitRunID != entry.SplitRunID ||
		transferAmount != entry.AmountKobo {
		return false, fmt.Errorf("ledger entry does not match completed transfer")
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO ledger_entries (
			id, user_id, split_run_id, transfer_id,
			entry_type, amount_kobo, currency, description
		)
		VALUES ($1, $2, $3, $4, 'allocation_debit', $5, 'NGN', $6)
		ON CONFLICT DO NOTHING
	`,
		entry.ID,
		entry.UserID,
		entry.SplitRunID,
		entry.TransferID,
		entry.AmountKobo,
		entry.Description,
	)
	if err != nil {
		return false, fmt.Errorf("insert allocation debit: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit allocation debit: %w", err)
	}

	return rows == 1, nil
}

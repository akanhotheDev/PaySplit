package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrTransferNotFound = errors.New("transfer not found")
var ErrIdempotencyConflict = errors.New("idempotency key already belongs to another transfer")

type Transfer struct {
	ID                string
	UserID            string
	SplitRunID        string
	DestinationID     string
	AmountKobo        int64
	IdempotencyKey    string
	Status            string
	ProviderReference sql.NullString
	FailureReason     sql.NullString
}

type TransferRepository struct {
	db *sql.DB
}

func NewTransferRepository(db *sql.DB) *TransferRepository {
	return &TransferRepository{db: db}
}

// Create returns the existing transfer when the same idempotency key is retried.
// Reusing a key with different transfer details is rejected.
func (r *TransferRepository) Create(
	ctx context.Context,
	transfer Transfer,
) (Transfer, bool, error) {
	if transfer.ID == "" ||
		transfer.UserID == "" ||
		transfer.SplitRunID == "" ||
		transfer.DestinationID == "" ||
		transfer.IdempotencyKey == "" ||
		transfer.AmountKobo <= 0 {
		return Transfer{}, false, fmt.Errorf("valid transfer details are required")
	}

	var stored Transfer
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO transfers (
			id, user_id, split_run_id, destination_id,
			amount_kobo, idempotency_key, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'pending')
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING id, user_id, split_run_id, destination_id,
		          amount_kobo, idempotency_key, status,
		          provider_reference, failure_reason
	`,
		transfer.ID,
		transfer.UserID,
		transfer.SplitRunID,
		transfer.DestinationID,
		transfer.AmountKobo,
		transfer.IdempotencyKey,
	).Scan(
		&stored.ID,
		&stored.UserID,
		&stored.SplitRunID,
		&stored.DestinationID,
		&stored.AmountKobo,
		&stored.IdempotencyKey,
		&stored.Status,
		&stored.ProviderReference,
		&stored.FailureReason,
	)

	if err == nil {
		return stored, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Transfer{}, false, fmt.Errorf("create transfer: %w", err)
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT id, user_id, split_run_id, destination_id,
		       amount_kobo, idempotency_key, status,
		       provider_reference, failure_reason
		FROM transfers
		WHERE idempotency_key = $1
	`,
		transfer.IdempotencyKey,
	).Scan(
		&stored.ID,
		&stored.UserID,
		&stored.SplitRunID,
		&stored.DestinationID,
		&stored.AmountKobo,
		&stored.IdempotencyKey,
		&stored.Status,
		&stored.ProviderReference,
		&stored.FailureReason,
	)
	if err != nil {
		return Transfer{}, false, fmt.Errorf("load existing transfer: %w", err)
	}

	if stored.UserID != transfer.UserID ||
		stored.SplitRunID != transfer.SplitRunID ||
		stored.DestinationID != transfer.DestinationID ||
		stored.AmountKobo != transfer.AmountKobo {
		return Transfer{}, false, ErrIdempotencyConflict
	}

	return stored, true, nil
}

// UpdateOutcome records a provider outcome without allowing a completed
// transfer to be changed back to a non-completed state.
func (r *TransferRepository) UpdateOutcome(
	ctx context.Context,
	userID string,
	transferID string,
	status string,
	providerReference sql.NullString,
	failureReason sql.NullString,
) error {
	switch status {
	case "processing", "completed", "failed", "unknown":
	default:
		return fmt.Errorf("invalid transfer status %q", status)
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE transfers
		SET status = $1,
		    provider_reference = COALESCE($2, provider_reference),
		    failure_reason = $3,
		    updated_at = NOW()
		WHERE id = $4
		  AND user_id = $5
		  AND status <> 'completed'
	`,
		status,
		providerReference,
		failureReason,
		transferID,
		userID,
	)
	if err != nil {
		return fmt.Errorf("update transfer outcome: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		var exists bool
		err := r.db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM transfers
				WHERE id = $1 AND user_id = $2
			)
		`, transferID, userID).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return ErrTransferNotFound
		}
	}

	return nil
}

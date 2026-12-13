package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestTransferRepositoryIdempotencyAndOutcome(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	destinationID := testUUID(t)
	receiptID := testUUID(t)
	splitRunID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, 'integration-test')
	`, userID, userID+"@transfer-test.local")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	}()

	_, err = db.ExecContext(ctx, `
		INSERT INTO destinations (
			id, user_id, name, destination_type
		)
		VALUES ($1, $2, 'Test destination', 'savings')
	`, destinationID, userID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO salary_receipts (
			id, user_id, provider, provider_reference,
			amount_kobo, currency, status
		)
		VALUES ($1, $2, 'test-provider', $3, 5000000, 'NGN', 'received')
	`, receiptID, userID, "transfer-test-"+userID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO split_runs (
			id, user_id, salary_receipt_id, salary_amount_kobo,
			allocated_amount_kobo, remaining_amount_kobo, status
		)
		VALUES ($1, $2, $3, 5000000, 0, 5000000, 'pending')
	`, splitRunID, userID, receiptID)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewTransferRepository(db)

	transfer := Transfer{
		ID:             testUUID(t),
		UserID:         userID,
		SplitRunID:     splitRunID,
		DestinationID:  destinationID,
		AmountKobo:     1500000,
		IdempotencyKey: "transfer-" + userID,
	}

	first, duplicate, err := repo.Create(ctx, transfer)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate {
		t.Fatal("first transfer should not be a duplicate")
	}

	retry := transfer
	retry.ID = testUUID(t)

	second, duplicate, err := repo.Create(ctx, retry)
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate {
		t.Fatal("retry should return an existing transfer")
	}
	if first.ID != second.ID {
		t.Fatal("retry created a different transfer")
	}

	conflict := transfer
	conflict.ID = testUUID(t)
	conflict.AmountKobo++

	_, _, err = repo.Create(ctx, conflict)
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}

	providerRef := sql.NullString{String: "provider-ref-" + userID, Valid: true}
	if err := repo.UpdateOutcome(
		ctx, userID, first.ID, "completed", providerRef, sql.NullString{},
	); err != nil {
		t.Fatal(err)
	}

	if err := repo.UpdateOutcome(
		ctx, userID, first.ID, "failed", sql.NullString{},
		sql.NullString{String: "late failure", Valid: true},
	); err != nil {
		t.Fatal(err)
	}

	var status string
	var storedReference sql.NullString
	err = db.QueryRowContext(ctx, `
		SELECT status, provider_reference
		FROM transfers
		WHERE id = $1
	`, first.ID).Scan(&status, &storedReference)
	if err != nil {
		t.Fatal(err)
	}
	if status != "completed" {
		t.Fatalf("completed transfer changed to %q", status)
	}
	if !storedReference.Valid || storedReference.String != providerRef.String {
		t.Fatal("provider reference was not preserved")
	}

	err = repo.UpdateOutcome(
		ctx, userID, testUUID(t), "completed",
		sql.NullString{}, sql.NullString{},
	)
	if !errors.Is(err, ErrTransferNotFound) {
		t.Fatalf("expected transfer not found, got %v", err)
	}
}

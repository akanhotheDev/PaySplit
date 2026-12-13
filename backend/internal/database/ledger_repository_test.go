package database

import (
	"context"
	"database/sql"
	"testing"
)

func TestLedgerRepositoryRecordsCompletedTransferOnce(t *testing.T) {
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
	`, userID, userID+"@ledger-test.local")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	}()

	_, err = db.ExecContext(ctx, `
		INSERT INTO destinations (id, user_id, name, destination_type)
		VALUES ($1, $2, 'Ledger test', 'savings')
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
	`, receiptID, userID, "ledger-test-"+userID)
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

	transferRepo := NewTransferRepository(db)
	ledgerRepo := NewLedgerRepository(db)

	transfer, _, err := transferRepo.Create(ctx, Transfer{
		ID:             testUUID(t),
		UserID:         userID,
		SplitRunID:     splitRunID,
		DestinationID:  destinationID,
		AmountKobo:     1500000,
		IdempotencyKey: "ledger-transfer-" + userID,
	})
	if err != nil {
		t.Fatal(err)
	}

	entry := LedgerEntry{
		ID:          testUUID(t),
		UserID:      userID,
		SplitRunID:  splitRunID,
		TransferID:  sql.NullString{String: transfer.ID, Valid: true},
		AmountKobo:  transfer.AmountKobo,
		Description: "Test allocation debit",
	}

	created, err := ledgerRepo.RecordAllocationDebit(ctx, entry)
	if err == nil {
		t.Fatal("incomplete transfer should be rejected")
	}
	if created {
		t.Fatal("incomplete transfer must not create a debit")
	}

	err = transferRepo.UpdateOutcome(
		ctx, userID, transfer.ID, "completed",
		sql.NullString{String: "ledger-provider-ref-" + userID, Valid: true},
		sql.NullString{},
	)
	if err != nil {
		t.Fatal(err)
	}

	created, err = ledgerRepo.RecordAllocationDebit(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first completed-transfer debit should be created")
	}

	entry.ID = testUUID(t)
	created, err = ledgerRepo.RecordAllocationDebit(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("duplicate debit should not be created")
	}

	var debitCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM ledger_entries
		WHERE transfer_id = $1
		  AND entry_type = 'allocation_debit'
	`, transfer.ID).Scan(&debitCount)
	if err != nil {
		t.Fatal(err)
	}
	if debitCount != 1 {
		t.Fatalf("expected exactly one debit, got %d", debitCount)
	}
}

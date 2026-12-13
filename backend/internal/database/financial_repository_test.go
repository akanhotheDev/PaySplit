package database

import (
	"context"
	"errors"
	"testing"
)

func TestRecordSalaryReceiptIsIdempotent(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	receiptID := testUUID(t)
	splitRunID := testUUID(t)
	ledgerID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, 'integration-test')
	`, userID, userID+"@test.local")
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	}()

	repo := NewFinancialRepository(db)

	receipt := SalaryReceipt{
		ID:                receiptID,
		UserID:            userID,
		Provider:          "test-provider",
		ProviderReference: "salary-event-" + userID,
		AmountKobo:        25000000,
	}

	firstReceipt, firstRun, duplicate, err :=
		repo.RecordSalaryReceipt(ctx, receipt, splitRunID, ledgerID)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate {
		t.Fatal("first receipt should not be marked duplicate")
	}

	secondReceipt, secondRun, duplicate, err :=
		repo.RecordSalaryReceipt(ctx, receipt, testUUID(t), testUUID(t))
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate {
		t.Fatal("second receipt should be marked duplicate")
	}

	if firstReceipt.ID != secondReceipt.ID {
		t.Fatal("duplicate created a different receipt")
	}
	if firstRun.ID != secondRun.ID {
		t.Fatal("duplicate created a different split run")
	}

	var receiptCount, runCount, creditCount int
	err = db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM salary_receipts
			 WHERE provider = $1 AND provider_reference = $2),
			(SELECT COUNT(*) FROM split_runs
			 WHERE salary_receipt_id = $3),
			(SELECT COUNT(*) FROM ledger_entries
			 WHERE split_run_id = $4 AND entry_type = 'salary_credit')
	`, receipt.Provider, receipt.ProviderReference,
		firstReceipt.ID, firstRun.ID).Scan(
		&receiptCount, &runCount, &creditCount,
	)
	if err != nil {
		t.Fatal(err)
	}

	if receiptCount != 1 || runCount != 1 || creditCount != 1 {
		t.Fatalf("expected 1 receipt, 1 split run, 1 credit; got %d, %d, %d",
			receiptCount, runCount, creditCount)
	}

	_, _, _, err = repo.RecordSalaryReceipt(
		ctx,
		SalaryReceipt{
			ID:                testUUID(t),
			UserID:            userID,
			Provider:          receipt.Provider,
			ProviderReference: receipt.ProviderReference,
			AmountKobo:        receipt.AmountKobo + 100,
		},
		testUUID(t),
		testUUID(t),
	)
	if !errors.Is(err, ErrSalaryReferenceConflict) {
		t.Fatalf("expected reference conflict, got %v", err)
	}
}

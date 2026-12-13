package database

import (
	"context"
	"testing"
)

func TestSplitRunReconciliation(t *testing.T) {
	ctx := context.Background()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	destinationID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, 'integration-test')
	`, userID, userID+"@reconciliation-test.local")
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM ledger_entries WHERE user_id = $1`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM transfers WHERE user_id = $1`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM split_runs WHERE user_id = $1`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM salary_receipts WHERE user_id = $1`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM destinations WHERE user_id = $1`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	}()

	_, err = db.ExecContext(ctx, `
		INSERT INTO destinations (id, user_id, name, destination_type)
		VALUES ($1, $2, 'Reconciliation test', 'savings')
	`, destinationID, userID)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		statuses      []string
		wantAllocated int64
		wantRemaining int64
		wantStatus    string
	}{
		{
			name:          "all completed",
			statuses:      []string{"completed", "completed"},
			wantAllocated: 6000,
			wantRemaining: 4000,
			wantStatus:    "completed",
		},
		{
			name:          "partial failure",
			statuses:      []string{"completed", "failed"},
			wantAllocated: 3000,
			wantRemaining: 7000,
			wantStatus:    "failed",
		},
		{
			name:          "unknown outcome",
			statuses:      []string{"completed", "unknown"},
			wantAllocated: 3000,
			wantRemaining: 7000,
			wantStatus:    "reconciliation_required",
		},
		{
			name:          "no transfers",
			statuses:      nil,
			wantAllocated: 0,
			wantRemaining: 10000,
			wantStatus:    "pending",
		},
	}

	repo := NewSplitRunRepository(db)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			receiptID := testUUID(t)
			runID := testUUID(t)

			_, err := db.ExecContext(ctx, `
				INSERT INTO salary_receipts (
					id, user_id, provider, provider_reference,
					amount_kobo, currency, status
				)
				VALUES ($1, $2, 'test-provider', $3, 10000, 'NGN', 'received')
			`, receiptID, userID, "reconcile-"+runID)
			if err != nil {
				t.Fatal(err)
			}

			_, err = db.ExecContext(ctx, `
				INSERT INTO split_runs (
					id, user_id, salary_receipt_id, salary_amount_kobo,
					allocated_amount_kobo, remaining_amount_kobo, status
				)
				VALUES ($1, $2, $3, 10000, 0, 10000, 'pending')
			`, runID, userID, receiptID)
			if err != nil {
				t.Fatal(err)
			}

			for i, status := range tc.statuses {
				_, err = db.ExecContext(ctx, `
					INSERT INTO transfers (
						id, user_id, split_run_id, destination_id,
						amount_kobo, idempotency_key, status
					)
					VALUES ($1, $2, $3, $4, 3000, $5, $6)
				`,
					testUUID(t), userID, runID, destinationID,
					runID+"-"+string(rune('a'+i)), status,
				)
				if err != nil {
					t.Fatal(err)
				}
			}

			run, err := repo.Reconcile(ctx, userID, runID)
			if err != nil {
				t.Fatal(err)
			}

			if run.AllocatedAmountKobo != tc.wantAllocated {
				t.Errorf("allocated: got %d, want %d",
					run.AllocatedAmountKobo, tc.wantAllocated)
			}
			if run.RemainingAmountKobo != tc.wantRemaining {
				t.Errorf("remaining: got %d, want %d",
					run.RemainingAmountKobo, tc.wantRemaining)
			}
			if run.Status != tc.wantStatus {
				t.Errorf("status: got %q, want %q",
					run.Status, tc.wantStatus)
			}
		})
	}
}

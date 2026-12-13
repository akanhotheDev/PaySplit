package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestSalaryAccountRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping database integration test in short mode")
	}

	ctx := context.Background()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	accountID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, 'integration-test')
	`, userID, userID+"@salary-test.local")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)
	}()

	repo := NewSalaryAccountRepository(db)

	account := SalaryAccount{
		ID:                   accountID,
		UserID:               userID,
		AccountName:          "Test Customer",
		AccountNumber:        "9990001234",
		BankName:             "Test Bank",
		Currency:             "NGN",
		Provider:             "paystack",
		ProviderAccountID:    "provider-account-" + accountID,
		ProviderCustomerCode: "CUS_test123",
		Status:               "active",
	}

	if err := repo.Create(ctx, account); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	byProvider, err := repo.GetByProviderAccountID(
		ctx, account.Provider, account.ProviderAccountID,
	)
	if err != nil {
		t.Fatalf("GetByProviderAccountID() error = %v", err)
	}
	if byProvider.UserID != userID || byProvider.ID != accountID {
		t.Fatalf("provider lookup returned wrong owner: %+v", byProvider)
	}

	byNumber, err := repo.GetByAccountNumber(ctx, account.AccountNumber)
	if err != nil {
		t.Fatalf("GetByAccountNumber() error = %v", err)
	}
	if byNumber.UserID != userID {
		t.Fatalf("account number lookup returned wrong owner: %+v", byNumber)
	}

	_, err = repo.GetByProviderAccountID(ctx, "another-provider", account.ProviderAccountID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no row for wrong provider, got %v", err)
	}

	_, err = db.ExecContext(ctx, `
		UPDATE salary_accounts SET status = 'disabled' WHERE id = $1
	`, accountID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = repo.GetByAccountNumber(ctx, account.AccountNumber)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected disabled account to be unavailable, got %v", err)
	}
}

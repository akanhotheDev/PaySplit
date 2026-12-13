package database

import (
	"context"
	"database/sql"
	"fmt"
)

type SalaryAccount struct {
	ID                   string
	UserID               string
	AccountName          string
	AccountNumber        string
	BankName             string
	Currency             string
	Provider             string
	ProviderAccountID    string
	ProviderCustomerCode string
	Status               string
}

type SalaryAccountRepository struct {
	db *sql.DB
}

func NewSalaryAccountRepository(db *sql.DB) *SalaryAccountRepository {
	return &SalaryAccountRepository{db: db}
}

func (r *SalaryAccountRepository) Create(
	ctx context.Context,
	account SalaryAccount,
) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO salary_accounts (
			id, user_id, account_name, account_number,
			bank_name, currency, provider,
			provider_account_id, provider_customer_code, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		account.ID,
		account.UserID,
		account.AccountName,
		account.AccountNumber,
		account.BankName,
		account.Currency,
		account.Provider,
		nullableString(account.ProviderAccountID),
		nullableString(account.ProviderCustomerCode),
		account.Status,
	)
	if err != nil {
		return fmt.Errorf("create salary account: %w", err)
	}

	return nil
}

func (r *SalaryAccountRepository) GetByProviderAccountID(
	ctx context.Context,
	provider string,
	providerAccountID string,
) (SalaryAccount, error) {
	var account SalaryAccount

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, account_name, account_number,
		       bank_name, currency, provider,
		       COALESCE(provider_account_id, ''),
		       COALESCE(provider_customer_code, ''), status
		FROM salary_accounts
		WHERE provider = $1 AND provider_account_id = $2
	`,
		provider,
		providerAccountID,
	).Scan(
		&account.ID,
		&account.UserID,
		&account.AccountName,
		&account.AccountNumber,
		&account.BankName,
		&account.Currency,
		&account.Provider,
		&account.ProviderAccountID,
		&account.ProviderCustomerCode,
		&account.Status,
	)
	if err != nil {
		return SalaryAccount{}, fmt.Errorf("get salary account by provider ID: %w", err)
	}

	return account, nil
}

func (r *SalaryAccountRepository) GetByAccountNumber(
	ctx context.Context,
	accountNumber string,
) (SalaryAccount, error) {
	var account SalaryAccount

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, account_name, account_number,
		       bank_name, currency, provider,
		       COALESCE(provider_account_id, ''),
		       COALESCE(provider_customer_code, ''), status
		FROM salary_accounts
		WHERE account_number = $1 AND status = 'active'
	`,
		accountNumber,
	).Scan(
		&account.ID,
		&account.UserID,
		&account.AccountName,
		&account.AccountNumber,
		&account.BankName,
		&account.Currency,
		&account.Provider,
		&account.ProviderAccountID,
		&account.ProviderCustomerCode,
		&account.Status,
	)
	if err != nil {
		return SalaryAccount{}, fmt.Errorf("get salary account by account number: %w", err)
	}

	return account, nil
}

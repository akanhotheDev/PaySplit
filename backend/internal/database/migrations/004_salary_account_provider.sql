ALTER TABLE salary_accounts
    ADD COLUMN provider TEXT NOT NULL DEFAULT 'legacy',
    ADD COLUMN provider_account_id TEXT,
    ADD COLUMN provider_customer_code TEXT,
    ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
        CHECK (status IN ('pending', 'active', 'disabled'));

CREATE UNIQUE INDEX idx_salary_accounts_provider_account
    ON salary_accounts(provider, provider_account_id)
    WHERE provider_account_id IS NOT NULL;

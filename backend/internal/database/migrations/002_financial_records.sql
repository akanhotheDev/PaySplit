CREATE TABLE salary_receipts (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    provider TEXT NOT NULL,
    provider_reference TEXT NOT NULL,
    amount_kobo BIGINT NOT NULL CHECK (amount_kobo > 0),
    currency CHAR(3) NOT NULL DEFAULT 'NGN',
    status TEXT NOT NULL CHECK (
        status IN ('received', 'processing', 'completed', 'failed', 'reconciliation_required')
    ),
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (provider, provider_reference),
    UNIQUE (user_id, id)
);

CREATE TABLE split_runs (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    salary_receipt_id UUID NOT NULL UNIQUE REFERENCES salary_receipts(id),
    salary_amount_kobo BIGINT NOT NULL CHECK (salary_amount_kobo > 0),
    allocated_amount_kobo BIGINT NOT NULL DEFAULT 0 CHECK (allocated_amount_kobo >= 0),
    remaining_amount_kobo BIGINT NOT NULL CHECK (remaining_amount_kobo >= 0),
    status TEXT NOT NULL CHECK (
        status IN ('pending', 'processing', 'completed', 'failed', 'reconciliation_required')
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, id)
);

CREATE TABLE transfers (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    split_run_id UUID NOT NULL REFERENCES split_runs(id),
    destination_id UUID NOT NULL,
    amount_kobo BIGINT NOT NULL CHECK (amount_kobo > 0),
    idempotency_key TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK (
        status IN ('pending', 'processing', 'completed', 'failed', 'unknown')
    ),
    provider_reference TEXT,
    failure_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (user_id, destination_id)
        REFERENCES destinations(user_id, id)
);

CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    split_run_id UUID NOT NULL REFERENCES split_runs(id),
    transfer_id UUID REFERENCES transfers(id),
    entry_type TEXT NOT NULL CHECK (
        entry_type IN ('salary_credit', 'allocation_debit', 'allocation_return')
    ),
    amount_kobo BIGINT NOT NULL CHECK (amount_kobo > 0),
    currency CHAR(3) NOT NULL DEFAULT 'NGN',
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_salary_receipts_user_received
    ON salary_receipts(user_id, received_at DESC);

CREATE INDEX idx_split_runs_user_created
    ON split_runs(user_id, created_at DESC);

CREATE INDEX idx_transfers_split_run
    ON transfers(split_run_id);

CREATE INDEX idx_ledger_entries_user_created
    ON ledger_entries(user_id, created_at DESC);

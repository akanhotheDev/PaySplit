CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE salary_accounts (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_name TEXT NOT NULL,
    account_number TEXT NOT NULL UNIQUE,
    bank_name TEXT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'NGN',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, id)
);

CREATE TABLE destinations (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    destination_type TEXT NOT NULL CHECK (
        destination_type IN ('savings', 'bank_transfer', 'other')
    ),
    account_name TEXT,
    account_number TEXT,
    bank_name TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, id)
);

CREATE TABLE allocation_rules (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    destination_id UUID NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    allocation_type TEXT NOT NULL CHECK (
        allocation_type IN ('fixed', 'percentage')
    ),
    value BIGINT NOT NULL CHECK (value > 0),
    priority INTEGER NOT NULL CHECK (priority > 0),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (user_id, destination_id)
        REFERENCES destinations(user_id, id)
);

CREATE INDEX idx_salary_accounts_user_id
    ON salary_accounts(user_id);

CREATE INDEX idx_destinations_user_id
    ON destinations(user_id);

CREATE INDEX idx_allocation_rules_user_priority
    ON allocation_rules(user_id, priority);

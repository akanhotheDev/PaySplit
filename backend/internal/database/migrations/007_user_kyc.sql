CREATE TABLE user_kyc (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'not_started'
        CHECK (status IN (
            'not_started',
            'pending',
            'verified',
            'rejected',
            'action_required'
        )),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE kyc_checks (
    id UUID PRIMARY KEY,
    kyc_id UUID NOT NULL REFERENCES user_kyc(id) ON DELETE CASCADE,
    check_type TEXT NOT NULL
        CHECK (check_type IN ('nin', 'bvn', 'liveness')),
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'verified',
            'rejected',
            'action_required'
        )),
    provider TEXT NOT NULL,
    provider_reference TEXT,
    failure_code TEXT,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_kyc_checks_kyc_id
    ON kyc_checks(kyc_id);

CREATE UNIQUE INDEX idx_kyc_checks_provider_reference
    ON kyc_checks(provider, provider_reference)
    WHERE provider_reference IS NOT NULL;

CREATE UNIQUE INDEX idx_kyc_checks_one_pending
    ON kyc_checks(kyc_id, check_type)
    WHERE status = 'pending';

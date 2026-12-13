package database

import (
	"context"
	"database/sql"
	"fmt"
)

type KYCProfile struct {
	ID        string
	UserID    string
	Status    string
	CreatedAt string
	UpdatedAt string
}

type KYCRepository struct {
	db *sql.DB
}

func NewKYCRepository(db *sql.DB) *KYCRepository {
	return &KYCRepository{db: db}
}

func (r *KYCRepository) GetOrCreate(
	ctx context.Context,
	userID string,
	profileID string,
) (KYCProfile, error) {
	if userID == "" || profileID == "" {
		return KYCProfile{}, fmt.Errorf("user ID and profile ID are required")
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_kyc (id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`, profileID, userID)
	if err != nil {
		return KYCProfile{}, fmt.Errorf("create KYC profile: %w", err)
	}

	var profile KYCProfile

	err = r.db.QueryRowContext(ctx, `
		SELECT id, user_id, status,
		       created_at::text, updated_at::text
		FROM user_kyc
		WHERE user_id = $1
	`, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.Status,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return KYCProfile{}, fmt.Errorf("get KYC profile: %w", err)
	}

	return profile, nil
}

type KYCCheck struct {
	ID                string
	KYCID             string
	CheckType         string
	Status            string
	Provider          string
	ProviderReference string
	FailureCode       string
	SubmittedAt       string
	CompletedAt       string
}

func (r *KYCRepository) ListChecks(
	ctx context.Context,
	userID string,
) ([]KYCCheck, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			c.id,
			c.kyc_id,
			c.check_type,
			c.status,
			c.provider,
			COALESCE(c.provider_reference, ''),
			COALESCE(c.failure_code, ''),
			c.submitted_at::text,
			COALESCE(c.completed_at::text, '')
		FROM kyc_checks c
		INNER JOIN user_kyc k ON k.id = c.kyc_id
		WHERE k.user_id = $1
		ORDER BY c.submitted_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list KYC checks: %w", err)
	}
	defer rows.Close()

	var checks []KYCCheck

	for rows.Next() {
		var check KYCCheck

		if err := rows.Scan(
			&check.ID,
			&check.KYCID,
			&check.CheckType,
			&check.Status,
			&check.Provider,
			&check.ProviderReference,
			&check.FailureCode,
			&check.SubmittedAt,
			&check.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan KYC check: %w", err)
		}

		checks = append(checks, check)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate KYC checks: %w", err)
	}

	return checks, nil
}

func (r *KYCRepository) CreateCheck(
	ctx context.Context,
	userID string,
	check KYCCheck,
) error {
	if userID == "" || check.ID == "" || check.Provider == "" {
		return fmt.Errorf("user ID, check ID and provider are required")
	}

	switch check.CheckType {
	case "nin", "bvn", "liveness":
	default:
		return fmt.Errorf("invalid KYC check type")
	}

	result, err := r.db.ExecContext(ctx, `
		INSERT INTO kyc_checks (
			id, kyc_id, check_type, status, provider
		)
		SELECT $1, k.id, $2, 'pending', $3
		FROM user_kyc k
		WHERE k.user_id = $4
	`, check.ID, check.CheckType, check.Provider, userID)
	if err != nil {
		return fmt.Errorf("create KYC check: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check KYC check insertion: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("KYC profile not found")
	}

	return nil
}

func (r *KYCRepository) UpdateCheckStatus(
	ctx context.Context,
	userID string,
	checkID string,
	status string,
	providerReference string,
	failureCode string,
) error {
	if userID == "" || checkID == "" {
		return fmt.Errorf("user ID and check ID are required")
	}

	switch status {
	case "pending", "verified", "rejected", "action_required":
	default:
		return fmt.Errorf("invalid KYC check status")
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE kyc_checks c
		SET
			status = $1,
			provider_reference = COALESCE(
				NULLIF($2, ''),
				c.provider_reference
			),
			failure_code = NULLIF($3, ''),
			completed_at = CASE
				WHEN $1 = 'pending' THEN NULL
				ELSE COALESCE(c.completed_at, NOW())
			END,
			updated_at = NOW()
		FROM user_kyc k
		WHERE c.kyc_id = k.id
		  AND k.user_id = $4
		  AND c.id = $5
	`, status, providerReference, failureCode, userID, checkID)
	if err != nil {
		return fmt.Errorf("update KYC check status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check KYC status update: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("KYC check not found")
	}

	return nil
}

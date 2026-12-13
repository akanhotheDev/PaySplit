package database

import (
	"context"
	"database/sql"
	"fmt"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	PhoneNumber  string
	Role         string
}

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user User) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (
			id, email, password_hash, first_name, last_name, phone_number
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.PhoneNumber,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *UserRepository) CreateWithKYC(
	ctx context.Context,
	user User,
	kycID string,
) error {
	if user.ID == "" || kycID == "" {
		return fmt.Errorf("user ID and KYC ID are required")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin registration transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO users (
			id, email, password_hash, first_name, last_name, phone_number
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.PhoneNumber,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_kyc (id, user_id)
		VALUES ($1, $2)
	`, kycID, user.ID)
	if err != nil {
		return fmt.Errorf("create KYC profile: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit registration transaction: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (User, error) {
	var user User

	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash,
		       COALESCE(first_name, ''),
		       COALESCE(last_name, ''),
		       COALESCE(phone_number, ''), role
		FROM users
		WHERE email = $1
	`, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.PhoneNumber,
		&user.Role,
	)
	if err != nil {
		return User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id string,
) (User, error) {
	var user User

	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash,
		       COALESCE(first_name, ''),
		       COALESCE(last_name, ''),
		       COALESCE(phone_number, ''), role
		FROM users
		WHERE id = $1
	`, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.PhoneNumber,
		&user.Role,
	)
	if err != nil {
		return User{}, fmt.Errorf("get user by ID: %w", err)
	}

	return user, nil
}

func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	id string,
	firstName string,
	lastName string,
	phoneNumber string,
) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users
		SET first_name = $2,
		    last_name = $3,
		    phone_number = $4,
		    updated_at = NOW()
		WHERE id = $1
	`, id, firstName, lastName, phoneNumber)
	if err != nil {
		return fmt.Errorf("update user profile: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check profile update: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetAdminOverview returns aggregate user counts for the admin dashboard.
func (r *UserRepository) GetAdminOverview(ctx context.Context) (int, int, error) {
	var totalUsers, adminUsers int

	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE role = 'admin')
		FROM users
	`).Scan(&totalUsers, &adminUsers)
	if err != nil {
		return 0, 0, fmt.Errorf("get admin overview: %w", err)
	}

	return totalUsers, adminUsers, nil
}

// ListUsers returns safe account details for the admin user-management page.
func (r *UserRepository) ListUsers(
	ctx context.Context,
	limit int,
	offset int,
) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, email,
		       COALESCE(first_name, ''),
		       COALESCE(last_name, ''),
		       COALESCE(phone_number, ''),
		       role
		FROM users
		ORDER BY created_at DESC, id
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)

	for rows.Next() {
		var user User

		if err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.FirstName,
			&user.LastName,
			&user.PhoneNumber,
			&user.Role,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

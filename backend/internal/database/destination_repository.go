package database

import (
	"context"
	"database/sql"
	"fmt"
)

type Destination struct {
	ID            string
	UserID        string
	Name          string
	Type          string
	AccountName   string
	AccountNumber string
	BankName      string
}

type DestinationRepository struct {
	db *sql.DB
}

func NewDestinationRepository(db *sql.DB) *DestinationRepository {
	return &DestinationRepository{db: db}
}

func (r *DestinationRepository) Create(ctx context.Context, d Destination) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO destinations (
			id, user_id, name, destination_type,
			account_name, account_number, bank_name
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		d.ID,
		d.UserID,
		d.Name,
		d.Type,
		nullableString(d.AccountName),
		nullableString(d.AccountNumber),
		nullableString(d.BankName),
	)
	if err != nil {
		return fmt.Errorf("create destination: %w", err)
	}

	return nil
}

func (r *DestinationRepository) GetByID(
	ctx context.Context,
	userID string,
	destinationID string,
) (Destination, error) {
	var d Destination

	err := r.db.QueryRowContext(ctx, `
		SELECT
			id, user_id, name, destination_type,
			COALESCE(account_name, ''),
			COALESCE(account_number, ''),
			COALESCE(bank_name, '')
		FROM destinations
		WHERE user_id = $1 AND id = $2
	`, userID, destinationID).Scan(
		&d.ID,
		&d.UserID,
		&d.Name,
		&d.Type,
		&d.AccountName,
		&d.AccountNumber,
		&d.BankName,
	)
	if err != nil {
		return Destination{}, fmt.Errorf("get destination: %w", err)
	}

	return d, nil
}

func (r *DestinationRepository) ListByUser(
	ctx context.Context,
	userID string,
) ([]Destination, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			id, user_id, name, destination_type,
			COALESCE(account_name, ''),
			COALESCE(account_number, ''),
			COALESCE(bank_name, '')
		FROM destinations
		WHERE user_id = $1
		ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list destinations: %w", err)
	}
	defer rows.Close()

	var destinations []Destination

	for rows.Next() {
		var d Destination

		if err := rows.Scan(
			&d.ID,
			&d.UserID,
			&d.Name,
			&d.Type,
			&d.AccountName,
			&d.AccountNumber,
			&d.BankName,
		); err != nil {
			return nil, fmt.Errorf("scan destination: %w", err)
		}

		destinations = append(destinations, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate destinations: %w", err)
	}

	return destinations, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *DestinationRepository) Update(
	ctx context.Context,
	d Destination,
) (Destination, error) {
	err := r.db.QueryRowContext(ctx, `
		UPDATE destinations
		SET name = $1,
		    account_name = $2,
		    account_number = $3,
		    bank_name = $4
		WHERE user_id = $5 AND id = $6
		RETURNING
			id, user_id, name, destination_type,
			COALESCE(account_name, ''),
			COALESCE(account_number, ''),
			COALESCE(bank_name, '')
	`,
		d.Name,
		nullableString(d.AccountName),
		nullableString(d.AccountNumber),
		nullableString(d.BankName),
		d.UserID,
		d.ID,
	).Scan(
		&d.ID,
		&d.UserID,
		&d.Name,
		&d.Type,
		&d.AccountName,
		&d.AccountNumber,
		&d.BankName,
	)

	if err != nil {
		return Destination{}, fmt.Errorf("update destination: %w", err)
	}

	return d, nil
}

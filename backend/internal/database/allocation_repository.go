package database

import (
	"context"
	"database/sql"
	"fmt"
)

type AllocationRule struct {
	ID            string
	UserID        string
	DestinationID string
	Name          string
	Category      string
	Type          string
	Value         int64
	Priority      int
	Enabled       bool
}

type AllocationRuleRepository struct {
	db *sql.DB
}

func NewAllocationRuleRepository(db *sql.DB) *AllocationRuleRepository {
	return &AllocationRuleRepository{db: db}
}

func (r *AllocationRuleRepository) Create(ctx context.Context, rule AllocationRule) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO allocation_rules (
			id, user_id, destination_id, name, category,
			allocation_type, value, priority, enabled
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`,
		rule.ID,
		rule.UserID,
		rule.DestinationID,
		rule.Name,
		rule.Category,
		rule.Type,
		rule.Value,
		rule.Priority,
		rule.Enabled,
	)
	if err != nil {
		return fmt.Errorf("create allocation rule: %w", err)
	}

	return nil
}

func (r *AllocationRuleRepository) GetByID(
	ctx context.Context,
	userID string,
	ruleID string,
) (AllocationRule, error) {
	var rule AllocationRule

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, destination_id, name, category,
			allocation_type, value, priority, enabled
		FROM allocation_rules
		WHERE user_id = $1 AND id = $2
	`, userID, ruleID).Scan(
		&rule.ID,
		&rule.UserID,
		&rule.DestinationID,
		&rule.Name,
		&rule.Category,
		&rule.Type,
		&rule.Value,
		&rule.Priority,
		&rule.Enabled,
	)
	if err != nil {
		return AllocationRule{}, fmt.Errorf("get allocation rule: %w", err)
	}

	return rule, nil
}

func (r *AllocationRuleRepository) ListByUser(
	ctx context.Context,
	userID string,
) ([]AllocationRule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, destination_id, name, category,
			allocation_type, value, priority, enabled
		FROM allocation_rules
		WHERE user_id = $1
		ORDER BY priority ASC, created_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list allocation rules: %w", err)
	}
	defer rows.Close()

	var rules []AllocationRule

	for rows.Next() {
		var rule AllocationRule

		if err := rows.Scan(
			&rule.ID,
			&rule.UserID,
			&rule.DestinationID,
			&rule.Name,
			&rule.Category,
			&rule.Type,
			&rule.Value,
			&rule.Priority,
			&rule.Enabled,
		); err != nil {
			return nil, fmt.Errorf("scan allocation rule: %w", err)
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate allocation rules: %w", err)
	}

	return rules, nil
}

func (r *AllocationRuleRepository) Update(ctx context.Context, rule AllocationRule) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE allocation_rules
		SET destination_id = $1,
		    name = $2,
		    category = $3,
		    allocation_type = $4,
		    value = $5,
		    priority = $6,
		    enabled = $7,
		    updated_at = NOW()
		WHERE id = $8 AND user_id = $9
	`,
		rule.DestinationID,
		rule.Name,
		rule.Category,
		rule.Type,
		rule.Value,
		rule.Priority,
		rule.Enabled,
		rule.ID,
		rule.UserID,
	)
	if err != nil {
		return fmt.Errorf("update allocation rule: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated allocation rule: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *AllocationRuleRepository) Delete(ctx context.Context, userID, ruleID string) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM allocation_rules
		WHERE user_id = $1 AND id = $2
	`, userID, ruleID)
	if err != nil {
		return fmt.Errorf("delete allocation rule: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted allocation rule: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

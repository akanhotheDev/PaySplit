package database

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
)

func TestAllocationRuleRepository(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL is not set; skipping database integration test")
	}

	ctx := context.Background()

	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	otherUserID := testUUID(t)
	destinationID := testUUID(t)
	otherDestinationID := testUUID(t)
	ruleID := testUUID(t)
	secondRuleID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, $3), ($4, $5, $6)
	`,
		userID, userID+"@rules.test", "test-hash",
		otherUserID, otherUserID+"@rules.test", "test-hash",
	)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_, _ = db.ExecContext(ctx,
			"DELETE FROM users WHERE id IN ($1, $2)",
			userID, otherUserID,
		)
	}()

	_, err = db.ExecContext(ctx, `
		INSERT INTO destinations (id, user_id, name, destination_type)
		VALUES ($1, $2, 'Savings', 'savings'),
		       ($3, $4, 'Other Savings', 'savings')
	`,
		destinationID, userID,
		otherDestinationID, otherUserID,
	)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewAllocationRuleRepository(db)

	first := AllocationRule{
		ID:            ruleID,
		UserID:        userID,
		DestinationID: destinationID,
		Name:          "Emergency Savings",
		Category:      "savings",
		Type:          "percentage",
		Value:         2000,
		Priority:      2,
		Enabled:       true,
	}

	second := AllocationRule{
		ID:            secondRuleID,
		UserID:        userID,
		DestinationID: destinationID,
		Name:          "Rent",
		Category:      "housing",
		Type:          "fixed",
		Value:         10000000,
		Priority:      1,
		Enabled:       true,
	}

	if err := repo.Create(ctx, first); err != nil {
		t.Fatalf("Create(first) error = %v", err)
	}

	if err := repo.Create(ctx, second); err != nil {
		t.Fatalf("Create(second) error = %v", err)
	}

	got, err := repo.GetByID(ctx, userID, ruleID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != first.ID || got.DestinationID != destinationID {
		t.Fatalf("unexpected rule: %+v", got)
	}

	if got.Value != first.Value || got.Type != first.Type {
		t.Fatalf("rule values mismatch: %+v", got)
	}

	_, err = repo.GetByID(ctx, otherUserID, ruleID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another user should not access this rule; got error %v", err)
	}

	rules, err := repo.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListByUser() error = %v", err)
	}

	if len(rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rules))
	}

	if rules[0].ID != secondRuleID || rules[1].ID != ruleID {
		t.Fatalf("rules are not ordered by priority: %+v", rules)
	}

	otherRules, err := repo.ListByUser(ctx, otherUserID)
	if err != nil {
		t.Fatalf("ListByUser() for another user error = %v", err)
	}

	if len(otherRules) != 0 {
		t.Fatalf("expected no rules for another user, got %+v", otherRules)
	}

	invalidRule := AllocationRule{
		ID:            testUUID(t),
		UserID:        userID,
		DestinationID: otherDestinationID,
		Name:          "Invalid Cross-User Rule",
		Category:      "savings",
		Type:          "fixed",
		Value:         1000,
		Priority:      3,
		Enabled:       true,
	}

	if err := repo.Create(ctx, invalidRule); err == nil {
		t.Fatal("expected database to reject a destination owned by another user")
	}
}

func TestAllocationRuleRepositoryUpdateAndDelete(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL not set")
	}

	ctx := context.Background()
	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	userID := testUUID(t)
	otherUserID := testUUID(t)
	destinationID := testUUID(t)
	ruleID := testUUID(t)

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, 'test-hash'), ($3, $4, 'test-hash')
	`, userID, userID+"@test.local", otherUserID, otherUserID+"@test.local")
	if err != nil {
		t.Fatal(err)
	}
	defer db.ExecContext(ctx, `DELETE FROM users WHERE id IN ($1, $2)`, userID, otherUserID)

	_, err = db.ExecContext(ctx, `
		INSERT INTO destinations (id, user_id, name, destination_type)
		VALUES ($1, $2, 'Savings', 'savings')
	`, destinationID, userID)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewAllocationRuleRepository(db)
	rule := AllocationRule{
		ID:            ruleID,
		UserID:        userID,
		DestinationID: destinationID,
		Name:          "Monthly Savings",
		Category:      "savings",
		Type:          "fixed",
		Value:         500000,
		Priority:      1,
		Enabled:       true,
	}

	if err := repo.Create(ctx, rule); err != nil {
		t.Fatal(err)
	}

	rule.Name = "Updated Savings"
	rule.Value = 750000
	rule.Enabled = false

	if err := repo.Update(ctx, rule); err != nil {
		t.Fatalf("update rule: %v", err)
	}

	updated, err := repo.GetByID(ctx, userID, ruleID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Updated Savings" || updated.Value != 750000 || updated.Enabled {
		t.Fatalf("unexpected updated rule: %+v", updated)
	}

	if err := repo.Update(ctx, AllocationRule{
		ID:            ruleID,
		UserID:        otherUserID,
		DestinationID: destinationID,
		Name:          "Unauthorized",
		Category:      "savings",
		Type:          "fixed",
		Value:         100,
		Priority:      1,
		Enabled:       true,
	}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected unauthorized update to return sql.ErrNoRows, got %v", err)
	}

	if err := repo.Delete(ctx, otherUserID, ruleID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected unauthorized delete to return sql.ErrNoRows, got %v", err)
	}

	if err := repo.Delete(ctx, userID, ruleID); err != nil {
		t.Fatalf("delete rule: %v", err)
	}

	if _, err := repo.GetByID(ctx, userID, ruleID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected deleted rule to be absent, got %v", err)
	}
}

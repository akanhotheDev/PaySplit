package database

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
)

func TestUserRepository(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL not set")
	}

	ctx := context.Background()
	db, err := Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := ApplyMigrations(ctx, db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	repo := NewUserRepository(db)

	userID := testUUID(t)
	user := User{
		ID:           userID,
		Email:        userID + "@test.local",
		PasswordHash: "test-password-hash",
	}

	if err := repo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	defer db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, userID)

	got, err := repo.GetByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}

	if got.ID != user.ID {
		t.Errorf("expected ID %s, got %s", user.ID, got.ID)
	}
	if got.Email != user.Email {
		t.Errorf("expected email %s, got %s", user.Email, got.Email)
	}
	if got.PasswordHash != user.PasswordHash {
		t.Errorf("password hash was not preserved")
	}

	if err := repo.Create(ctx, user); err == nil {
		t.Fatal("expected duplicate email insertion to fail")
	}

	_, err = repo.GetByEmail(ctx, "missing-user@test.local")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

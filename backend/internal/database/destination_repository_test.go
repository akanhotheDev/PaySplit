package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

func testUUID(t *testing.T) string {
	t.Helper()

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	encoded := hex.EncodeToString(b)

	return encoded[0:8] + "-" +
		encoded[8:12] + "-" +
		encoded[12:16] + "-" +
		encoded[16:20] + "-" +
		encoded[20:32]
}

func TestDestinationRepository(t *testing.T) {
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

	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, $3), ($4, $5, $6)
	`,
		userID, userID+"@test.local", "test-hash",
		otherUserID, otherUserID+"@test.local", "test-hash",
	)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE id IN ($1, $2)", userID, otherUserID)
	}()

	repo := NewDestinationRepository(db)

	destination := Destination{
		ID:     destinationID,
		UserID: userID,
		Name:   "Personal Savings",
		Type:   "savings",
	}

	if err := repo.Create(ctx, destination); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(ctx, userID, destinationID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if got.ID != destinationID || got.UserID != userID {
		t.Fatalf("GetByID() returned unexpected destination: %+v", got)
	}

	if got.Name != destination.Name || got.Type != destination.Type {
		t.Fatalf("destination details mismatch: got %+v", got)
	}

	if got.AccountName != "" || got.AccountNumber != "" || got.BankName != "" {
		t.Fatalf("expected empty optional fields, got %+v", got)
	}

	_, err = repo.GetByID(ctx, otherUserID, destinationID)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another user should not access this destination; got error %v", err)
	}

	destinations, err := repo.ListByUser(ctx, userID)
	if err != nil {
		t.Fatalf("ListByUser() error = %v", err)
	}

	if len(destinations) != 1 || destinations[0].ID != destinationID {
		t.Fatalf("unexpected destination list: %+v", destinations)
	}

	otherDestinations, err := repo.ListByUser(ctx, otherUserID)
	if err != nil {
		t.Fatalf("ListByUser() for another user error = %v", err)
	}

	if len(otherDestinations) != 0 {
		t.Fatalf("expected no destinations for another user, got %+v", otherDestinations)
	}
}

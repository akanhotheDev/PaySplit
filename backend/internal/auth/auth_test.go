package auth

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	password := "SecurePass123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash == password {
		t.Fatal("password must not be stored as plain text")
	}

	if err := CheckPassword(password, hash); err != nil {
		t.Fatalf("valid password rejected: %v", err)
	}

	if err := CheckPassword("WrongPassword123", hash); err == nil {
		t.Fatal("invalid password was accepted")
	}
}

func TestPasswordLengthValidation(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected short password to be rejected")
	}

	if _, err := HashPassword(string(make([]byte, 73))); err == nil {
		t.Fatal("expected password over 72 bytes to be rejected")
	}
}

func TestJWTGenerationAndValidation(t *testing.T) {
	manager, err := NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := manager.GenerateToken("user-123")
	if err != nil {
		t.Fatal(err)
	}

	userID, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatal(err)
	}

	if userID != "user-123" {
		t.Fatalf("expected user-123, got %s", userID)
	}
}

func TestJWTRejectsInvalidToken(t *testing.T) {
	manager, err := NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := manager.ValidateToken("invalid.token.value"); err == nil {
		t.Fatal("expected invalid token to be rejected")
	}
}

func TestJWTRejectsDifferentSecret(t *testing.T) {
	manager1, err := NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	manager2, err := NewManager(
		"abcdef0123456789abcdef0123456789",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := manager1.GenerateToken("user-123")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := manager2.ValidateToken(token); err == nil {
		t.Fatal("token signed with another secret was accepted")
	}
}

func TestNewManagerRejectsWeakConfiguration(t *testing.T) {
	if _, err := NewManager("short", "paysplit", 15*time.Minute); err == nil {
		t.Fatal("expected weak secret to be rejected")
	}

	if _, err := NewManager(
		"0123456789abcdef0123456789abcdef",
		"",
		15*time.Minute,
	); err == nil {
		t.Fatal("expected empty issuer to be rejected")
	}

	if _, err := NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		0,
	); err == nil {
		t.Fatal("expected zero token lifetime to be rejected")
	}
}

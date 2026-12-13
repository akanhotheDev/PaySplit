package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
)

func TestRegisterCreatesUserAndRejectsDuplicate(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL is not set")
	}

	ctx := context.Background()

	db, err := database.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	manager, err := auth.NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	email := fmt.Sprintf("register-%d@example.com", time.Now().UnixNano())
	password := "securePassword123"

	defer func() {
		_, _ = db.ExecContext(ctx, "DELETE FROM users WHERE email = $1", email)
	}()

	handler := NewAuthHandler(database.NewUserRepository(db), manager)

	body := fmt.Sprintf(
		`{"email":%q,"password":%q,"firstName":"Test","lastName":"User","phoneNumber":"+2348012345678"}`,
		email,
		password,
	)

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var response authResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}

	if response.UserID == "" || response.Token == "" {
		t.Fatal("expected user ID and JWT token")
	}

	user, err := database.NewUserRepository(db).GetByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}

	if user.PasswordHash == password {
		t.Fatal("password was stored in plain text")
	}

	if err := auth.CheckPassword(password, user.PasswordHash); err != nil {
		t.Fatal("stored password hash does not match original password")
	}

	if _, err := manager.ValidateToken(response.Token); err != nil {
		t.Fatalf("returned JWT is invalid: %v", err)
	}
	// Test successful login.
	loginHandler := handler

	loginReq := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(body),
	)
	loginRec := httptest.NewRecorder()

	loginHandler.Login(loginRec, loginReq)

	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected login status 200, got %d: %s",
			loginRec.Code, loginRec.Body.String())
	}

	var loginResponse authResponse
	if err := json.NewDecoder(loginRec.Body).Decode(&loginResponse); err != nil {
		t.Fatal(err)
	}

	if loginResponse.Token == "" || loginResponse.UserID != response.UserID {
		t.Fatal("login returned invalid user ID or token")
	}

	if _, err := manager.ValidateToken(loginResponse.Token); err != nil {
		t.Fatalf("login returned invalid JWT: %v", err)
	}

	// Test incorrect password.
	wrongPasswordBody := fmt.Sprintf(
		`{"email":%q,"password":%q}`,
		email,
		"WrongPassword123",
	)

	wrongPasswordReq := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(wrongPasswordBody),
	)
	wrongPasswordRec := httptest.NewRecorder()

	loginHandler.Login(wrongPasswordRec, wrongPasswordReq)

	if wrongPasswordRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for incorrect password, got %d",
			wrongPasswordRec.Code)
	}

	// Test unknown email.
	unknownEmailBody := `{"email":"unknown@example.com","password":"securePassword123"}`

	unknownEmailReq := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(unknownEmailBody),
	)
	unknownEmailRec := httptest.NewRecorder()

	loginHandler.Login(unknownEmailRec, unknownEmailReq)

	if unknownEmailRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown email, got %d",
			unknownEmailRec.Code)
	}

	duplicateReq := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body))
	duplicateRec := httptest.NewRecorder()

	handler.Register(duplicateRec, duplicateReq)

	if duplicateRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d: %s",
			duplicateRec.Code, duplicateRec.Body.String())
	}
}

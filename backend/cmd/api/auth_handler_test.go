package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/akanhotheDev/PaySplit/internal/auth"
)

func TestRegisterRejectsInvalidRequests(t *testing.T) {
	manager, err := auth.NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	handler := NewAuthHandler(nil, manager)

	tests := []struct {
		name string
		body string
	}{
		{"invalid email", `{"email":"not-an-email","password":"password123"}`},
		{"missing email", `{"email":"","password":"password123"}`},
		{"short password", `{"email":"user@example.com","password":"short"}`},
		{"unknown field", `{"email":"user@example.com","password":"password123","admin":true}`},
		{"invalid JSON", `{"email":`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/register",
				strings.NewReader(tt.body),
			)
			rec := httptest.NewRecorder()

			handler.Register(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestRegisterRejectsWrongMethod(t *testing.T) {
	handler := NewAuthHandler(nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

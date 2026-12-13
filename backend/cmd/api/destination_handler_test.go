package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/akanhotheDev/PaySplit/internal/auth"
)

func TestDestinationHandlerRequiresAuthentication(t *testing.T) {
	handler := NewDestinationHandler(nil)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"create destination", http.MethodPost, "/destinations"},
		{"list destinations", http.MethodGet, "/destinations"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			if tt.method == http.MethodPost {
				handler.Create(rec, req)
			} else {
				handler.List(rec, req)
			}

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected status 401, got %d", rec.Code)
			}
		})
	}
}

func TestDestinationHandlerRejectsInvalidInput(t *testing.T) {
	handler := NewDestinationHandler(nil)

	manager, err := auth.NewManager(
		"0123456789abcdef0123456789abcdef",
		"paysplit",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	token, err := manager.GenerateToken("test-user")
	if err != nil {
		t.Fatal(err)
	}

	protectedHandler := auth.Middleware(manager, http.HandlerFunc(handler.Create))

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing name",
			body: `{"name":"","type":"savings"}`,
		},
		{
			name: "invalid destination type",
			body: `{"name":"My Savings","type":"crypto"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/destinations",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Authorization", "Bearer "+token)

			rec := httptest.NewRecorder()
			protectedHandler.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

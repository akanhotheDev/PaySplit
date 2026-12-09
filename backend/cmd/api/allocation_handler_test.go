package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculateAllocationHandler(t *testing.T) {
	body := `{
		"salaryKobo": 10000000,
		"rules": [
			{
				"id": "savings",
				"name": "Savings",
				"category": "savings",
				"type": "fixed",
				"value": 8000000,
				"priority": 1,
				"destination": "savings-account",
				"enabled": true
			},
			{
				"id": "rent",
				"name": "Rent",
				"category": "bills",
				"type": "fixed",
				"value": 5000000,
				"priority": 2,
				"destination": "rent-account",
				"enabled": true
			}
		]
	}`

	req := httptest.NewRequest(http.MethodPost, "/allocations/calculate", strings.NewReader(body))
	rec := httptest.NewRecorder()

	calculateAllocationHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("expected application/json, got %q", contentType)
	}

	response := rec.Body.String()

	expectedValues := []string{
		`"totalAllocatedKobo":10000000`,
		`"remainingKobo":0`,
		`"allocatedKobo":2000000`,
		`"shortfallKobo":3000000`,
	}

	for _, expected := range expectedValues {
		if !strings.Contains(response, expected) {
			t.Errorf("response should contain %s; got %s", expected, response)
		}
	}
}
func TestCalculateAllocationHandlerRejectsInvalidJSON(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodPost,
		"/allocations/calculate",
		strings.NewReader(`{"salaryKobo":`),
	)
	rec := httptest.NewRecorder()

	calculateAllocationHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCalculateAllocationHandlerRejectsNegativeSalary(t *testing.T) {
	body := `{"salaryKobo":-1000,"rules":[]}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/allocations/calculate",
		strings.NewReader(body),
	)
	rec := httptest.NewRecorder()

	calculateAllocationHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

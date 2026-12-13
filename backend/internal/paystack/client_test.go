package paystack

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientRejectsInvalidSecret(t *testing.T) {
	_, err := NewClient("invalid-key", nil)
	if err == nil {
		t.Fatal("expected invalid secret key to be rejected")
	}
}

func TestVerifyTransaction(t *testing.T) {
	tests := []struct {
		name          string
		response      string
		statusCode    int
		wantErr       bool
		wantReference string
	}{
		{
			name:          "successful verification",
			response:      `{"status":true,"message":"Verification successful","data":{"id":123,"status":"success","reference":"salary-123","amount":50000000,"currency":"NGN","domain":"test"}}`,
			statusCode:    http.StatusOK,
			wantReference: "salary-123",
		},
		{
			name:       "unsuccessful verification",
			response:   `{"status":false,"message":"Verification failed","data":{}}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "mismatched reference",
			response:   `{"status":true,"message":"Verification successful","data":{"reference":"different-reference","status":"success"}}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "zero transaction amount",
			response:   `{"status":true,"data":{"reference":"salary-123","status":"success","amount":0,"currency":"NGN","domain":"test"}}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "wrong currency",
			response:   `{"status":true,"data":{"reference":"salary-123","status":"success","amount":50000000,"currency":"USD","domain":"test"}}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "wrong transaction domain",
			response:   `{"status":true,"data":{"reference":"salary-123","status":"success","amount":50000000,"currency":"NGN","domain":"live"}}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
		{
			name:       "provider server error",
			response:   `{"status":false}`,
			statusCode: http.StatusInternalServerError,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("method = %s, want GET", r.Method)
				}
				if r.URL.Path != "/transaction/verify/salary-123" {
					t.Errorf("path = %s", r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer sk_test_example" {
					t.Error("missing or incorrect authorization header")
				}

				w.WriteHeader(tt.statusCode)
				_, _ = fmt.Fprint(w, tt.response)
			}))
			defer server.Close()

			client, err := NewClient("sk_test_example", server.Client())
			if err != nil {
				t.Fatal(err)
			}
			client.baseURL = server.URL

			got, err := client.VerifyTransaction(context.Background(), "salary-123")
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected verification error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Reference != tt.wantReference {
				t.Fatalf("reference = %q, want %q", got.Reference, tt.wantReference)
			}
		})
	}
}

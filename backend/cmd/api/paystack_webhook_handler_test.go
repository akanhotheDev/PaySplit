package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/akanhotheDev/PaySplit/internal/database"
	"github.com/akanhotheDev/PaySplit/internal/paystack"
)

type fakePaystackVerifier struct {
	transaction paystack.Transaction
	err         error
	calls       int
}

func (f *fakePaystackVerifier) VerifyTransaction(
	_ context.Context,
	reference string,
) (paystack.Transaction, error) {
	f.calls++
	return f.transaction, f.err
}

type fakeSalaryAccountLookup struct {
	account database.SalaryAccount
	err     error
	calls   int
}

func (f *fakeSalaryAccountLookup) GetByAccountNumber(
	_ context.Context,
	_ string,
) (database.SalaryAccount, error) {
	f.calls++
	return f.account, f.err
}

type fakeSalaryReceiptRecorder struct {
	calls int
}

func (f *fakeSalaryReceiptRecorder) RecordSalaryReceipt(
	_ context.Context,
	receipt database.SalaryReceipt,
	_ string,
	_ string,
) (database.SalaryReceipt, database.SplitRun, bool, error) {
	f.calls++
	return receipt, database.SplitRun{}, false, nil
}

func signLegacyWebhook(body []byte, secret string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestPaystackWebhookHandler(t *testing.T) {
	body := []byte(`{
		"event":"charge.success",
		"data":{
			"status":"success",
			"reference":"salary-123",
			"amount":50000000,
			"currency":"NGN",
			"authorization":{
				"channel":"dedicated_nuban",
				"receiver_bank_account_number":"9930000902"
			}
		}
	}`)

	tests := []struct {
		name            string
		signature       string
		transaction     paystack.Transaction
		account         database.SalaryAccount
		wantStatus      int
		wantRecordCalls int
	}{
		{
			name:      "valid payment",
			signature: "valid",
			transaction: paystack.Transaction{
				Status: "success", Reference: "salary-123",
				Amount: 50000000, Currency: "NGN",
			},
			account: database.SalaryAccount{
				UserID: "user-123", Provider: "paystack", Status: "active",
			},
			wantStatus: http.StatusOK, wantRecordCalls: 1,
		},
		{
			name:       "invalid signature",
			signature:  "invalid",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:      "verified amount mismatch",
			signature: "valid",
			transaction: paystack.Transaction{
				Status: "success", Reference: "salary-123",
				Amount: 40000000, Currency: "NGN",
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:      "wrong account provider",
			signature: "valid",
			transaction: paystack.Transaction{
				Status: "success", Reference: "salary-123",
				Amount: 50000000, Currency: "NGN",
			},
			account: database.SalaryAccount{
				UserID: "user-123", Provider: "legacy", Status: "active",
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:      "inactive account",
			signature: "valid",
			transaction: paystack.Transaction{
				Status: "success", Reference: "salary-123",
				Amount: 50000000, Currency: "NGN",
			},
			account: database.SalaryAccount{
				UserID: "user-123", Provider: "paystack", Status: "disabled",
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := &fakePaystackVerifier{transaction: tt.transaction}
			accounts := &fakeSalaryAccountLookup{account: tt.account}
			recorder := &fakeSalaryReceiptRecorder{}

			handler := NewPaystackWebhookHandler(
				verifier, accounts, recorder,
				"sk_test_example", "",
			)

			req := httptest.NewRequest(http.MethodPost, "/webhooks/paystack", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")

			signature := signLegacyWebhook(body, "sk_test_example")
			if tt.signature == "invalid" {
				signature = "invalid"
			}
			if tt.signature != "" {
				req.Header.Set("X-Paystack-Signature", signature)
			}

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s",
					response.Code, tt.wantStatus, response.Body.String())
			}
			if recorder.calls != tt.wantRecordCalls {
				t.Fatalf("record calls = %d, want %d",
					recorder.calls, tt.wantRecordCalls)
			}
		})
	}
}

func TestPaystackWebhookHandlerRejectsWrongMethod(t *testing.T) {
	handler := NewPaystackWebhookHandler(nil, nil, nil, "sk_test_example", "")
	req := httptest.NewRequest(http.MethodGet, "/webhooks/paystack", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, req)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}

func TestPaystackWebhookHandlerRejectsInvalidJSONAfterSignature(t *testing.T) {
	body := []byte(`{`)
	handler := NewPaystackWebhookHandler(nil, nil, nil, "sk_test_example", "")

	req := httptest.NewRequest(http.MethodPost, "/webhooks/paystack", strings.NewReader(string(body)))
	req.Header.Set("X-Paystack-Signature", signLegacyWebhook(body, "sk_test_example"))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestLegacySignatureHelper(t *testing.T) {
	body := []byte(`{"event":"charge.success"}`)
	signature := signLegacyWebhook(body, "sk_test_example")

	if signature == "" || len(signature) != sha512.Size*2 {
		t.Fatal(fmt.Sprintf("unexpected signature: %q", signature))
	}
}

package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/akanhotheDev/PaySplit/internal/database"
	"github.com/akanhotheDev/PaySplit/internal/paystack"
)

type paystackTransactionVerifier interface {
	VerifyTransaction(context.Context, string) (paystack.Transaction, error)
}

type salaryAccountLookup interface {
	GetByAccountNumber(context.Context, string) (database.SalaryAccount, error)
}

type salaryReceiptRecorder interface {
	RecordSalaryReceipt(
		context.Context,
		database.SalaryReceipt,
		string,
		string,
	) (database.SalaryReceipt, database.SplitRun, bool, error)
}

type PaystackWebhookHandler struct {
	verifier      paystackTransactionVerifier
	accounts      salaryAccountLookup
	financial     salaryReceiptRecorder
	apiSecret     string
	webhookSecret string
}

func NewPaystackWebhookHandler(
	verifier paystackTransactionVerifier,
	accounts salaryAccountLookup,
	financial salaryReceiptRecorder,
	apiSecret string,
	webhookSecret string,
) *PaystackWebhookHandler {
	return &PaystackWebhookHandler{
		verifier:      verifier,
		accounts:      accounts,
		financial:     financial,
		apiSecret:     apiSecret,
		webhookSecret: webhookSecret,
	}
}

func (h *PaystackWebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid webhook body", http.StatusBadRequest)
		return
	}

	now := time.Now()

	currentSignature := r.Header.Get("Paystack-Signature")
	legacySignature := r.Header.Get("X-Paystack-Signature")

	valid := false
	if currentSignature != "" && h.webhookSecret != "" {
		valid = paystack.VerifyWebhookSignature(
			body, currentSignature, h.webhookSecret, now,
		)
	} else if legacySignature != "" {
		valid = paystack.VerifyLegacyWebhookSignature(
			body, legacySignature, h.apiSecret,
		)
	}

	if !valid {
		http.Error(w, "invalid webhook signature", http.StatusUnauthorized)
		return
	}

	event, err := paystack.ParseDVAChargeSuccess(body)
	if err != nil {
		http.Error(w, "unsupported or invalid payment event", http.StatusBadRequest)
		return
	}

	verified, err := h.verifier.VerifyTransaction(r.Context(), event.Reference)
	if err != nil {
		http.Error(w, "could not verify payment", http.StatusBadGateway)
		return
	}

	if verified.Reference != event.Reference ||
		verified.Amount != event.Amount ||
		verified.Currency != event.Currency ||
		verified.Status != "success" {
		http.Error(w, "verified payment does not match webhook", http.StatusUnprocessableEntity)
		return
	}

	account, err := h.accounts.GetByAccountNumber(
		r.Context(),
		strings.TrimSpace(event.Authorization.ReceiverBankAccountNumber),
	)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "request cancelled", http.StatusRequestTimeout)
			return
		}
		http.Error(w, "receiving account not found", http.StatusUnprocessableEntity)
		return
	}

	if account.Provider != "paystack" ||
		account.Status != "active" ||
		account.UserID == "" {
		http.Error(w, "receiving account is not eligible", http.StatusUnprocessableEntity)
		return
	}

	receiptID, err := newUUID()
	if err != nil {
		http.Error(w, "could not create payment record", http.StatusInternalServerError)
		return
	}
	splitRunID, err := newUUID()
	if err != nil {
		http.Error(w, "could not create payment record", http.StatusInternalServerError)
		return
	}
	ledgerEntryID, err := newUUID()
	if err != nil {
		http.Error(w, "could not create payment record", http.StatusInternalServerError)
		return
	}

	_, _, _, err = h.financial.RecordSalaryReceipt(
		r.Context(),
		database.SalaryReceipt{
			ID:                receiptID,
			UserID:            account.UserID,
			Provider:          "paystack",
			ProviderReference: verified.Reference,
			AmountKobo:        verified.Amount,
			Status:            "received",
		},
		splitRunID,
		ledgerEntryID,
	)
	if err != nil {
		http.Error(w, "could not record payment", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

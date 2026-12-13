package main

import (
	"net/http"

	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
)

type FinancialHandler struct {
	repository *database.FinancialRepository
}

func NewFinancialHandler(repository *database.FinancialRepository) *FinancialHandler {
	return &FinancialHandler{repository: repository}
}

type splitHistoryResponse struct {
	ReceiptID           string `json:"receiptId"`
	Provider            string `json:"provider"`
	AmountKobo          int64  `json:"amountKobo"`
	ReceiptStatus       string `json:"receiptStatus"`
	ReceivedAt          string `json:"receivedAt"`
	SplitRunID          string `json:"splitRunId"`
	AllocatedAmountKobo int64  `json:"allocatedAmountKobo"`
	RemainingAmountKobo int64  `json:"remainingAmountKobo"`
	SplitStatus         string `json:"splitStatus"`
}

func (h *FinancialHandler) ListHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	history, err := h.repository.ListSplitHistory(r.Context(), userID)
	if err != nil {
		http.Error(w, "could not retrieve financial history", http.StatusInternalServerError)
		return
	}

	response := make([]splitHistoryResponse, 0, len(history))
	for _, entry := range history {
		response = append(response, splitHistoryResponse{
			ReceiptID:           entry.ReceiptID,
			Provider:            entry.Provider,
			AmountKobo:          entry.AmountKobo,
			ReceiptStatus:       entry.ReceiptStatus,
			ReceivedAt:          entry.ReceivedAt.UTC().Format("2006-01-02T15:04:05Z"),
			SplitRunID:          entry.SplitRunID,
			AllocatedAmountKobo: entry.AllocatedAmountKobo,
			RemainingAmountKobo: entry.RemainingAmountKobo,
			SplitStatus:         entry.SplitStatus,
		})
	}

	writeJSON(w, http.StatusOK, response)
}

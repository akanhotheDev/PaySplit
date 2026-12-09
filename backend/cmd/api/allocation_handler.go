package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/akanhotheDev/PaySplit/internal/allocation"
)

type CalculateRequest struct {
	SalaryKobo int64             `json:"salaryKobo"`
	Rules      []allocation.Rule `json:"rules"`
}

func calculateAllocationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request CalculateRequest

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Reject additional JSON values or trailing data.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}

	result, err := allocation.Calculate(request.SalaryKobo, request.Rules)
	if err != nil {
		if errors.Is(err, allocation.ErrInvalidSalary) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(result); err != nil {
		return
	}
}

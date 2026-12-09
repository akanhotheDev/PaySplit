package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type DashboardResponse struct {
	SalaryReceivedKobo int64 `json:"salaryReceivedKobo"`
	AllocatedKobo      int64 `json:"allocatedKobo"`
	RemainingKobo      int64 `json:"remainingKobo"`
	ActiveRules        int   `json:"activeRules"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := HealthResponse{
		Status:  "ok",
		Service: "paysplit-api",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode health response: %v", err)
	}
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := DashboardResponse{
		SalaryReceivedKobo: 60000000,
		AllocatedKobo:      37500000,
		RemainingKobo:      12500000,
		ActiveRules:        4,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to encode dashboard response: %v", err)
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /dashboard", dashboardHandler)
	mux.HandleFunc("POST /allocations/calculate", calculateAllocationHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("PaySplit API starting on :8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

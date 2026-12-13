package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
	"github.com/akanhotheDev/PaySplit/internal/paystack"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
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

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowedOrigin := os.Getenv("FRONTEND_ORIGIN")

		if origin != "" && origin == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Add("Vary", "Origin")
		}

		if r.Method == http.MethodOptions {
			if origin != "" && origin != allowedOrigin {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	ctx := context.Background()

	db, err := database.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.ApplyMigrations(ctx, db); err != nil {
		log.Fatal(err)
	}

	manager, err := auth.NewManager(
		os.Getenv("JWT_SECRET"),
		os.Getenv("JWT_ISSUER"),
		15*time.Minute,
	)
	if err != nil {
		log.Fatalf("configure authentication: %v", err)
	}

	profileHandler := NewProfileHandler(database.NewUserRepository(db))
	adminUsers := database.NewUserRepository(db)
	adminHandler := NewAdminHandler(adminUsers)

	authHandler := NewAuthHandler(
		database.NewUserRepository(db),
		manager,
	)

	destinationRepository := database.NewDestinationRepository(db)

	destinationHandler := NewDestinationHandler(
		destinationRepository,
	)

	allocationRulesHandler := NewAllocationRulesHandler(
		database.NewAllocationRuleRepository(db),
		destinationRepository,
	)

	financialRepository := database.NewFinancialRepository(db)

	financialHandler := NewFinancialHandler(financialRepository)

	paystackSecret := os.Getenv("PAYSTACK_SECRET_KEY")
	paystackClient, err := paystack.NewClient(paystackSecret, nil)
	if err != nil {
		log.Fatalf("configure Paystack client: %v", err)
	}

	paystackWebhookHandler := NewPaystackWebhookHandler(
		paystackClient,
		database.NewSalaryAccountRepository(db),
		financialRepository,
		paystackSecret,
		os.Getenv("PAYSTACK_WEBHOOK_SECRET"),
	)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler)

	mux.Handle(
		"GET /admin/overview",

		auth.Middleware(
			manager,
			requireAdmin(adminUsers, http.HandlerFunc(adminHandler.Overview)),
		),
	)
	mux.Handle(
		"GET /admin/users",
		auth.Middleware(
			manager,
			requireAdmin(adminUsers, http.HandlerFunc(adminHandler.ListUsers)),
		),
	)
	mux.Handle("POST /webhooks/paystack", paystackWebhookHandler)
	mux.HandleFunc("POST /allocations/calculate", calculateAllocationHandler)

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	mux.Handle(
		"GET /profile",
		auth.Middleware(manager, http.HandlerFunc(profileHandler.Get)),
	)

	mux.Handle(
		"PUT /profile",
		auth.Middleware(manager, http.HandlerFunc(profileHandler.Update)),
	)

	mux.Handle(
		"POST /destinations",
		auth.Middleware(manager, http.HandlerFunc(destinationHandler.Create)),
	)

	mux.Handle(
		"GET /destinations",
		auth.Middleware(manager, http.HandlerFunc(destinationHandler.List)),
	)

	mux.Handle(
		"PUT /destinations/{id}",
		auth.Middleware(manager, http.HandlerFunc(destinationHandler.Update)),
	)

	mux.Handle(
		"GET /financial-history",
		auth.Middleware(manager, http.HandlerFunc(financialHandler.ListHistory)),
	)

	mux.Handle(
		"POST /allocation-rules",
		auth.Middleware(manager, http.HandlerFunc(allocationRulesHandler.Create)),
	)

	mux.Handle(
		"GET /allocation-rules",
		auth.Middleware(manager, http.HandlerFunc(allocationRulesHandler.List)),
	)

	mux.Handle(
		"PUT /allocation-rules/{id}",
		auth.Middleware(manager, http.HandlerFunc(allocationRulesHandler.Update)),
	)

	mux.Handle(
		"DELETE /allocation-rules/{id}",
		auth.Middleware(manager, http.HandlerFunc(allocationRulesHandler.Delete)),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: corsMiddleware(mux),
	}

	log.Printf("PaySplit API starting on :%s", port)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

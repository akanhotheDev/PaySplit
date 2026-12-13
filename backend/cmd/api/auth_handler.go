package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
	"github.com/jackc/pgx/v5/pgconn"
)

type AuthHandler struct {
	users   *database.UserRepository
	manager *auth.Manager
}

func NewAuthHandler(
	users *database.UserRepository,
	manager *auth.Manager,
) *AuthHandler {
	return &AuthHandler{
		users:   users,
		manager: manager,
	}
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
}

type authResponse struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Token  string `json:"token"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input registerRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		http.Error(w, "invalid email address", http.StatusBadRequest)
		return
	}

	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	phoneNumber := strings.TrimSpace(input.PhoneNumber)

	if firstName == "" || lastName == "" {
		http.Error(w, "first name and last name are required", http.StatusBadRequest)
		return
	}

	phoneDigits := strings.TrimPrefix(phoneNumber, "+")
	if len(phoneDigits) < 10 || len(phoneDigits) > 15 {
		http.Error(w, "invalid phone number", http.StatusBadRequest)
		return
	}
	for _, digit := range phoneDigits {
		if digit < '0' || digit > '9' {
			http.Error(w, "invalid phone number", http.StatusBadRequest)
			return
		}
	}

	passwordHash, err := auth.HashPassword(input.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, err := newUUID()
	if err != nil {
		http.Error(w, "could not create user", http.StatusInternalServerError)
		return
	}

	user := database.User{
		ID:           userID,
		Email:        email,
		PasswordHash: passwordHash,
		FirstName:    firstName,
		LastName:     lastName,
		PhoneNumber:  phoneNumber,
	}

	kycID, err := newUUID()
	if err != nil {
		http.Error(w, "could not create KYC profile", http.StatusInternalServerError)
		return
	}

	if err := h.users.CreateWithKYC(r.Context(), user, kycID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "email already registered", http.StatusConflict)
			return
		}

		http.Error(w, "could not register user", http.StatusInternalServerError)
		return
	}

	token, err := h.manager.GenerateToken(user.ID)
	if err != nil {
		http.Error(w, "could not create authentication token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(authResponse{
		UserID: user.ID,
		Email:  email,
		Token:  token,
	})
}
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input registerRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	user, err := h.users.GetByEmail(r.Context(), email)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := auth.CheckPassword(input.Password, user.PasswordHash); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := h.manager.GenerateToken(user.ID)
	if err != nil {
		http.Error(w, "could not create authentication token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(authResponse{
		UserID: user.ID,
		Email:  email,
		Token:  token,
	})
}

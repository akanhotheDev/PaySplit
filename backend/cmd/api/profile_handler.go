package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
)

type ProfileHandler struct {
	users *database.UserRepository
}

func NewProfileHandler(users *database.UserRepository) *ProfileHandler {
	return &ProfileHandler{users: users}
}

type profileResponse struct {
	UserID      string `json:"userId"`
	Email       string `json:"email"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
}

func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		http.Error(w, "could not retrieve profile", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(profileResponse{
		UserID:      user.ID,
		Email:       user.Email,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		PhoneNumber: user.PhoneNumber,
	}); err != nil {
		http.Error(w, "could not encode profile", http.StatusInternalServerError)
	}
}

type updateProfileRequest struct {
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
}

func (h *ProfileHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var input updateProfileRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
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

	if err := h.users.UpdateProfile(
		r.Context(), userID, firstName, lastName, phoneNumber,
	); err != nil {
		http.Error(w, "could not update profile", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

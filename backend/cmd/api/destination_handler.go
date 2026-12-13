package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
	"net/http"
	"strings"
)

type DestinationHandler struct {
	repository *database.DestinationRepository
}

func NewDestinationHandler(repository *database.DestinationRepository) *DestinationHandler {
	return &DestinationHandler{repository: repository}
}

type createDestinationRequest struct {
	Name          string `json:"name"`
	Type          string `json:"type"`
	AccountName   string `json:"accountName"`
	AccountNumber string `json:"accountNumber"`
	BankName      string `json:"bankName"`
}

type destinationResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	AccountName   string `json:"accountName"`
	AccountNumber string `json:"accountNumber"`
	BankName      string `json:"bankName"`
}

type updateDestinationRequest struct {
	Name          string `json:"name"`
	AccountName   string `json:"accountName"`
	AccountNumber string `json:"accountNumber"`
	BankName      string `json:"bankName"`
}

func (h *DestinationHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var request createDestinationRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.Name) == "" {
		http.Error(w, "destination name is required", http.StatusBadRequest)
		return
	}

	if request.Type != "savings" &&
		request.Type != "bank_transfer" &&
		request.Type != "other" {
		http.Error(w, "invalid destination type", http.StatusBadRequest)
		return
	}

	id, err := newUUID()
	if err != nil {
		http.Error(w, "could not create destination", http.StatusInternalServerError)
		return
	}

	destination := database.Destination{
		ID:            id,
		UserID:        userID,
		Name:          strings.TrimSpace(request.Name),
		Type:          request.Type,
		AccountName:   strings.TrimSpace(request.AccountName),
		AccountNumber: strings.TrimSpace(request.AccountNumber),
		BankName:      strings.TrimSpace(request.BankName),
	}

	if err := h.repository.Create(r.Context(), destination); err != nil {
		http.Error(w, "could not create destination", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, toDestinationResponse(destination))
}

func (h *DestinationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	destinations, err := h.repository.ListByUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "could not list destinations", http.StatusInternalServerError)
		return
	}

	response := make([]destinationResponse, 0, len(destinations))
	for _, destination := range destinations {
		response = append(response, toDestinationResponse(destination))
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *DestinationHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	destinationID := r.PathValue("id")
	if strings.TrimSpace(destinationID) == "" {
		http.Error(w, "destination ID is required", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var request updateDestinationRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		http.Error(w, "destination name is required", http.StatusBadRequest)
		return
	}

	destination, err := h.repository.Update(r.Context(), database.Destination{
		ID:            destinationID,
		UserID:        userID,
		Name:          request.Name,
		AccountName:   strings.TrimSpace(request.AccountName),
		AccountNumber: strings.TrimSpace(request.AccountNumber),
		BankName:      strings.TrimSpace(request.BankName),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "destination not found", http.StatusNotFound)
			return
		}
		http.Error(w, "could not update destination", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, toDestinationResponse(destination))
}

func toDestinationResponse(d database.Destination) destinationResponse {
	return destinationResponse{
		ID:            d.ID,
		Name:          d.Name,
		Type:          d.Type,
		AccountName:   d.AccountName,
		AccountNumber: d.AccountNumber,
		BankName:      d.BankName,
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

// newUUID generates a random UUID v4.
func newUUID() (string, error) {
	id, err := uuidV4()
	if err != nil {
		return "", errors.New("generate UUID")
	}
	return id, nil
}

func uuidV4() (string, error) {
	var id [16]byte

	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		id[0:4],
		id[4:6],
		id[6:8],
		id[8:10],
		id[10:16],
	), nil
}

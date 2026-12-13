package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/akanhotheDev/PaySplit/internal/allocation"
	"github.com/akanhotheDev/PaySplit/internal/auth"
	"github.com/akanhotheDev/PaySplit/internal/database"
)

type AllocationRulesHandler struct {
	repository            *database.AllocationRuleRepository
	destinationRepository *database.DestinationRepository
}

func NewAllocationRulesHandler(
	repository *database.AllocationRuleRepository,
	destinationRepository *database.DestinationRepository,
) *AllocationRulesHandler {
	return &AllocationRulesHandler{
		repository:            repository,
		destinationRepository: destinationRepository,
	}
}

type allocationRuleRequest struct {
	DestinationID string `json:"destinationId"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Type          string `json:"type"`
	Value         int64  `json:"value"`
	Priority      int    `json:"priority"`
	Enabled       bool   `json:"enabled"`
}

type allocationRuleResponse struct {
	ID            string `json:"id"`
	DestinationID string `json:"destinationId"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Type          string `json:"type"`
	Value         int64  `json:"value"`
	Priority      int    `json:"priority"`
	Enabled       bool   `json:"enabled"`
}

func (h *AllocationRulesHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var request allocationRuleRequest
	if !decodeAllocationRuleRequest(w, r, &request) {
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Category = strings.TrimSpace(request.Category)
	request.DestinationID = strings.TrimSpace(request.DestinationID)

	id, err := newUUID()
	if err != nil {
		http.Error(w, "could not create allocation rule", http.StatusInternalServerError)
		return
	}

	if err := validateAllocationRule(request, id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = h.destinationRepository.GetByID(
		r.Context(), userID, request.DestinationID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "destination not found", http.StatusBadRequest)
			return
		}
		http.Error(w, "could not verify destination", http.StatusInternalServerError)
		return
	}

	rule := database.AllocationRule{
		ID:            id,
		UserID:        userID,
		DestinationID: request.DestinationID,
		Name:          request.Name,
		Category:      request.Category,
		Type:          request.Type,
		Value:         request.Value,
		Priority:      request.Priority,
		Enabled:       true,
	}

	if err := h.repository.Create(r.Context(), rule); err != nil {
		http.Error(w, "could not create allocation rule", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, toAllocationRuleResponse(rule))
}

func (h *AllocationRulesHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	rules, err := h.repository.ListByUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "could not list allocation rules", http.StatusInternalServerError)
		return
	}

	response := make([]allocationRuleResponse, 0, len(rules))
	for _, rule := range rules {
		response = append(response, toAllocationRuleResponse(rule))
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *AllocationRulesHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ruleID := r.PathValue("id")
	if ruleID == "" {
		http.Error(w, "rule ID is required", http.StatusBadRequest)
		return
	}

	var request allocationRuleRequest
	if !decodeAllocationRuleRequest(w, r, &request) {
		return
	}

	request.Name = strings.TrimSpace(request.Name)
	request.Category = strings.TrimSpace(request.Category)
	request.DestinationID = strings.TrimSpace(request.DestinationID)

	if err := validateAllocationRule(request, ruleID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := h.destinationRepository.GetByID(
		r.Context(), userID, request.DestinationID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "destination not found", http.StatusBadRequest)
			return
		}
		http.Error(w, "could not verify destination", http.StatusInternalServerError)
		return
	}

	rule := database.AllocationRule{
		ID:            ruleID,
		UserID:        userID,
		DestinationID: request.DestinationID,
		Name:          request.Name,
		Category:      request.Category,
		Type:          request.Type,
		Value:         request.Value,
		Priority:      request.Priority,
		Enabled:       request.Enabled,
	}

	if err := h.repository.Update(r.Context(), rule); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "allocation rule not found", http.StatusNotFound)
			return
		}
		http.Error(w, "could not update allocation rule", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, toAllocationRuleResponse(rule))
}

func (h *AllocationRulesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ruleID := r.PathValue("id")
	if ruleID == "" {
		http.Error(w, "rule ID is required", http.StatusBadRequest)
		return
	}

	if err := h.repository.Delete(r.Context(), userID, ruleID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "allocation rule not found", http.StatusNotFound)
			return
		}
		http.Error(w, "could not delete allocation rule", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeAllocationRuleRequest(
	w http.ResponseWriter,
	r *http.Request,
	request *allocationRuleRequest,
) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}

	return true
}

func validateAllocationRule(request allocationRuleRequest, id string) error {
	rule := allocation.Rule{
		ID:          id,
		Name:        request.Name,
		Category:    request.Category,
		Type:        request.Type,
		Value:       request.Value,
		Priority:    request.Priority,
		Destination: request.DestinationID,
	}

	return rule.Validate()
}

func toAllocationRuleResponse(rule database.AllocationRule) allocationRuleResponse {
	return allocationRuleResponse{
		ID:            rule.ID,
		DestinationID: rule.DestinationID,
		Name:          rule.Name,
		Category:      rule.Category,
		Type:          rule.Type,
		Value:         rule.Value,
		Priority:      rule.Priority,
		Enabled:       rule.Enabled,
	}
}

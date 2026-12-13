package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/akanhotheDev/PaySplit/internal/database"
)

type AdminHandler struct {
	users *database.UserRepository
}

func NewAdminHandler(users *database.UserRepository) *AdminHandler {
	return &AdminHandler{users: users}
}

type AdminOverview struct {
	TotalUsers   int `json:"totalUsers"`
	AdminUsers   int `json:"adminUsers"`
	RegularUsers int `json:"regularUsers"`
}

type AdminUser struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"firstName"`
	LastName    string `json:"lastName"`
	PhoneNumber string `json:"phoneNumber"`
	Role        string `json:"role"`
}

func (h *AdminHandler) Overview(w http.ResponseWriter, r *http.Request) {
	totalUsers, adminUsers, err := h.users.GetAdminOverview(r.Context())
	if err != nil {
		log.Printf("admin overview failed: %v", err)
		http.Error(w, "could not load admin overview", http.StatusInternalServerError)
		return
	}

	overview := AdminOverview{
		TotalUsers:   totalUsers,
		AdminUsers:   adminUsers,
		RegularUsers: totalUsers - adminUsers,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(overview); err != nil {
		log.Printf("encode admin overview: %v", err)
	}
}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.ListUsers(r.Context(), 100, 0)
	if err != nil {
		log.Printf("admin list users failed: %v", err)
		http.Error(w, "could not load users", http.StatusInternalServerError)
		return
	}

	response := make([]AdminUser, 0, len(users))

	for _, user := range users {
		response = append(response, AdminUser{
			ID:          user.ID,
			Email:       user.Email,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			PhoneNumber: user.PhoneNumber,
			Role:        user.Role,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("encode admin users: %v", err)
	}
}

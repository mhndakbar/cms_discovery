package api

import (
	"encoding/json"
	"net/http"

	"github.com/mhndakbar/cms-discovery/internal/app"
	"github.com/mhndakbar/cms-discovery/internal/domain"
	"github.com/mhndakbar/cms-discovery/internal/dto"
)

const (
	loginTTL = 86400 // 24 hours
)

type UserHandler struct {
	users app.UserService
}

func NewUserHandler(users app.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// POST /v1/cms/login
// request body: {email: string, password: string}
// response body: {token: string}
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	token, err := h.users.Login(r.Context(), req.Email, req.Password, loginTTL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	resp := dto.LoginResponse{Token: token}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// POST /v1/cms/register
// request body: {email: string, password: string, role: string}
// response body: {user_id: int64}
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Could not decode request body", http.StatusBadRequest)
		return
	}

	userID, err := h.users.Register(r.Context(), req.Email, req.Password, domain.UserRole(req.Role))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := dto.RegisterUserResponse{UserID: userID}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

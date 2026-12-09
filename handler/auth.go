package handler

import (
	"encoding/json"
	"net/http"
	"wallet-api/middleware"
	"wallet-api/service"
)

func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJson(w, status, map[string]string{"error": msg})
}

/*
Create AuthHandler (service *service.AuthService) with 5 handlers:
Register (POST /api/v1/auth/register): Decodes {full_name, email, password}, calls h.service.Register(...), returns 201 with AuthResponse JSON.
Login (POST /api/v1/auth/login): Decodes {email, password}, calls h.service.Login(...), returns 200 with AuthResponse JSON.
ChangePassword (POST /api/v1/auth/change-password): Gets userID from middleware.GetUserIDFromContext(r.Context()), decodes {old_password, new_password}, calls h.service.ChangePassword(...), returns 200 {"message": "password updated successfully"}.
Logout (POST /api/v1/auth/logout): Gets jti & exp from middleware.GetTokenJTIFromContext / GetTokenExpFromContext, calls h.service.Logout(r.Context(), jti, exp), returns 200 {"message": "logged out successfully"}.
Me (GET /api/v1/auth/me): Gets userID from context, calls h.service.GetProfile(...), returns 200 map[string]any{"user": user, "wallet": wallet}.
*/

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type RegisterRequest struct {
	FullName string `json:"full_name"`
	Password string `json:"password"`
	Email    string `json:"email"`
}
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}
type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{
		service: s,
	}
}

func (a *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := a.service.Register(r.Context(), request.FullName, request.Email, request.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, resp)
}

func (a *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := a.service.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, resp)
}
func (a *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	id, _ := middleware.GetUserIDFromContext(r.Context())
	var request ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	err := a.service.ChangePassword(r.Context(), id, request.OldPassword, request.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, "Password changed successfully")
}

/*
Logout (POST /api/v1/auth/logout): Gets jti & exp from middleware.GetTokenJTIFromContext /
GetTokenExpFromContext, calls h.service.Logout(r.Context(), jti, exp), returns 200 {"message": "logged out successfully"}.
*/
func (a *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	jti, _ := middleware.GetTokenJTIFromContext(r.Context())
	exp, _ := middleware.GetTokenExpFromContext(r.Context())
	if err := a.service.Logout(r.Context(), jti, exp); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, "You are successfully logged out")
}

// Me (GET /api/v1/auth/me): Gets userID from context, calls h.service.GetProfile(...), returns 200 map[string]any{"user": user, "wallet": wallet}.
func (a *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	usID, _ := middleware.GetUserIDFromContext(r.Context())
	resp, err := a.service.GetProfile(r.Context(), usID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJson(w, http.StatusOK, resp)
}

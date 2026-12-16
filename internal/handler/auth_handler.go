package handler

import (
	"net/http"

	"autoschool/internal/dto"
	"autoschool/internal/middleware"
	"autoschool/internal/service"
	"autoschool/pkg/response"
)

type AuthHandler struct {
	svc service.IAuthService
}

func NewAuthHandler(svc service.IAuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// POST /api/v1/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Register(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, res)
}

// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := h.svc.Login(r.Context(), req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res)
}

// GET /api/v1/auth/me  (нужен токен)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	info, err := h.svc.Me(r.Context(), middleware.UserID(r.Context()))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, info)
}

// POST /api/v1/auth/logout  (нужен токен)
// Токены без сессий на сервере, поэтому «выход» делает фронт: удаляет токен из localStorage.
// Эндпоинт нужен для единообразия API и как место для будущих действий (журнал входов и т.п.).
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

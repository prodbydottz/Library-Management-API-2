package handlers

import (
	"context"
	"net/http"

	"github.com/dottzotb/library-management-api/internal/middleware"
	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type AuthService interface {
	Register(ctx context.Context, username, email, password string) (models.User, error)
	Login(ctx context.Context, login, password string) (string, models.User, error)
	Me(ctx context.Context, userID int64) (models.User, error)
	ParseToken(token string) (int64, string, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := response.Decode(r, &request); err != nil {
		response.Error(w, err)
		return
	}

	user, err := h.service.Register(r.Context(), request.Username, request.Email, request.Password)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := response.Decode(r, &request); err != nil {
		response.Error(w, err)
		return
	}

	token, user, err := h.service.Login(r.Context(), request.Login, request.Password)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		response.Error(w, response.Unauthorized("authentication required"))
		return
	}
	user, err := h.service.Me(r.Context(), identity.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, user)
}

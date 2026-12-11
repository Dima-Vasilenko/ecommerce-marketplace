package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/domain"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/service"
)

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type AuthService interface {
	Register(ctx context.Context, email, password string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (*service.LoginResult, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(serv AuthService) (*AuthHandler, error) {
	if serv == nil {
		return nil, errors.New("service is nill")
	}
	return &AuthHandler{
		service: serv,
	}, nil
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var request RegisterRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}

	user, err := h.service.Register(ctx, request.Email, request.Password)
	if err != nil {
		return err
	}

	if user == nil {
		return errors.New("register user: server return nil user")
	}

	response := RegisterResponse{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	if err := writeJSON(w, response, http.StatusCreated); err != nil {
		return err
	}
	return nil
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var req LoginRequest
	if err := readJSON(w, r, &req); err != nil {
		return err
	}

	result, err := h.service.Login(ctx, req.Email, req.Password)
	if err != nil {
		return err
	}

	if result == nil {
		return errors.New("nil result from service")
	}

	loginResponse := LoginResponse{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresAt:   result.ExpiresAt,
	}

	if err := writeJSON(w, loginResponse, http.StatusOK); err != nil {
		return err
	}
	return nil
}

package http

import (
	"errors"
	"log"
	"net/http"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/domain"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/service"
)

func handleError(w http.ResponseWriter, err error) {
	var badRequest BadRequestError

	switch {
	case errors.As(err, &badRequest):
		http.Error(w, badRequest.Message, http.StatusBadRequest)

	case errors.Is(err, ErrInvalidContentType):
		http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)

	case errors.Is(err, service.ErrIncorrectEmail),
		errors.Is(err, service.ErrIncorrectPassword),
		errors.Is(err, ErrInvalidRequest):
		http.Error(w, "bad request", http.StatusBadRequest)

	case errors.Is(err, domain.ErrEmailAlreadyExists):
		http.Error(w, "email already exists", http.StatusConflict)

	case errors.Is(err, service.ErrInvalidCredentials):
		http.Error(w, service.ErrInvalidCredentials.Error(), http.StatusUnauthorized)

	default:
		log.Printf("server error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

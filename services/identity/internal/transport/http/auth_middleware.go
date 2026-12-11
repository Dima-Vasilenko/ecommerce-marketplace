package http

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/auth"
	"github.com/google/uuid"
)

type userIDContextKey struct{}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, false
	}
	return userID, true
}

type AccessTokenValidator interface {
	ValidateToken(rowToken string) (*auth.AccessClaims, error)
}

type AuthMiddleware struct {
	validator AccessTokenValidator
}

func NewAuthMiddleware(validator AccessTokenValidator) (*AuthMiddleware, error) {
	if validator == nil {
		return nil, fmt.Errorf("access token validator is nil")
	}
	return &AuthMiddleware{
		validator: validator,
	}, nil
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authorization := r.Header.Get("Authorization")
		if authorization == "" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		parts := strings.Fields(authorization)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		claims, err := m.validator.ValidateToken(parts[1])
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if claims == nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey{}, userID)

		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

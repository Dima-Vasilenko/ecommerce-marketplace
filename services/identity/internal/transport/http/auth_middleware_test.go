package http

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/auth"
	"github.com/google/uuid"
)

func createMiddleware(t *testing.T) (*AuthMiddleware, string, uuid.UUID) {
	t.Helper()

	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	validator, err := auth.NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("creating validator: %v", err)
	}

	id := uuid.New()
	token, _, err := validator.GenerateToken(id)
	if err != nil {
		t.Fatalf("creating token: %v", err)
	}

	authMiddle, err := NewAuthMiddleware(validator)
	if err != nil {
		t.Fatalf("creating middleware: %v", err)
	}

	return authMiddle, token, id
}

func TestInvalidAuthorization(t *testing.T) {
	middleware, token, _ := createMiddleware(t)
	tests := []struct {
		name   string
		header string
	}{
		{
			name:   "missing authorization",
			header: "",
		},
		{
			name:   "wrong schema",
			header: "Basic " + token,
		},
		{
			name:   "missing token",
			header: "Basic ",
		},
		{
			name:   "extra token fileds",
			header: "Basic " + token + " some_extra",
		},
		{
			name:   "invalid token",
			header: "Basic " + "invalid.token.test",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			res := httptest.NewRecorder()

			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			handled := false

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handled = true
				w.WriteHeader(http.StatusOK)
			})

			middleware.RequireAuth(handler).ServeHTTP(res, req)

			if res.Code != http.StatusUnauthorized {
				t.Fatalf("expect %v, get %v", http.StatusUnauthorized, res.Code)
			}

			if handled {
				t.Errorf("handler must not be called")
			}
		})
	}
}

func TestValidJWTToken(t *testing.T) {
	authMiddleware, token, id := createMiddleware(t)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %v", token))
	res := httptest.NewRecorder()

	var userID uuid.UUID
	var ok bool

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok = UserIDFromContext(r.Context())
		if !ok {
			t.Fatalf("expect id in context")
		}
		fmt.Fprintf(w, "hello")
	})

	authMiddleware.RequireAuth(handler).ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expect %v, get %v", http.StatusOK, res.Code)
	}

	if userID != id {
		t.Errorf("expect %v, get %v", id, userID)
	}
}

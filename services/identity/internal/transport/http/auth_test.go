package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/domain"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/service"
	"github.com/google/uuid"
)

type FakeAuthService struct {
	user     *domain.User
	err      error
	called   bool
	email    string
	password string

	accessToken string
	expiresAt   time.Time
}

func (f *FakeAuthService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	f.called = true
	f.email = email
	f.password = password
	if f.err != nil {
		return nil, f.err
	}
	return f.user, nil
}

func (f *FakeAuthService) Login(ctx context.Context, email, password string) (*service.LoginResult, error) {
	f.called = true
	f.email = email
	f.password = password
	if f.err != nil {
		return nil, f.err
	}
	return &service.LoginResult{
		AccessToken: f.accessToken,
		ExpiresAt:   f.expiresAt,
	}, nil
}

func newTestHandler(t *testing.T, serv AuthService) *AuthHandler {
	t.Helper()

	authHandler, err := NewAuthHandler(serv)
	if err != nil {
		t.Fatalf("create handler: %v", err)
	}

	return authHandler
}

func TestSuccessfulRegistration(t *testing.T) {

	id := uuid.New()
	user := domain.User{ID: id, Email: "test@test.com"}

	serv := FakeAuthService{user: &user}

	authHandler := newTestHandler(t, &serv)

	request := RegisterRequest{Email: "test@test.com", Password: "1234qwer"}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler(res, req)

	if res.Code != http.StatusCreated {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusCreated)
	}

	if res.Header().Get("Content-Type") != "application/json" {
		t.Errorf("unexpected content-type: %v", res.Header().Get("Content-Type"))
	}

	var resp RegisterResponse
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("error in decoding response: %v", err)
	}

	if resp.Email != "test@test.com" || resp.ID != id {
		t.Errorf("expect equlce of email and id from request")
	}

	if !serv.called {
		t.Errorf("expect calling service")
	}
}

func TestEmptyBody(t *testing.T) {
	serv := FakeAuthService{}
	authHandler := newTestHandler(t, &serv)

	req := httptest.NewRequest(http.MethodPost, "/auth/register", nil)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusBadRequest)
	}

	if serv.called {
		t.Errorf("server must not be called")
	}
}

func TestTwoJsonObjects(t *testing.T) {
	serv := FakeAuthService{}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwer"}
	request2 := RegisterRequest{Email: "test2@test.com", Password: "1234qwer"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	body2, err := json.Marshal(request2)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(append(body, body2...)))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusBadRequest)
	}

	if serv.called {
		t.Errorf("server must not be called")
	}
}

func TestUnsupportedContentType(t *testing.T) {
	serv := FakeAuthService{}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwer"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "unsupproted")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusUnsupportedMediaType)
	}

	if serv.called {
		t.Errorf("server must not be called")
	}
}

func TestIncorrectEmail(t *testing.T) {
	serv := FakeAuthService{user: nil, err: service.ErrIncorrectEmail}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test", Password: "1234qwer"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusBadRequest)
	}
}

func TestIncorrectPassword(t *testing.T) {
	serv := FakeAuthService{user: nil, err: service.ErrIncorrectPassword}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwe"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusBadRequest)
	}
}

func TestExistedEmail(t *testing.T) {
	serv := FakeAuthService{user: nil, err: domain.ErrEmailAlreadyExists}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwer"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusConflict {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusConflict)
	}
}

func TestUndefinedError(t *testing.T) {
	serv := FakeAuthService{user: nil, err: errors.New("undefind error")}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwe"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusInternalServerError)
	}
}

func TestNilUser(t *testing.T) {
	serv := FakeAuthService{user: nil}
	authHandler := newTestHandler(t, &serv)

	request1 := RegisterRequest{Email: "test1@test.com", Password: "1234qwer"}
	body, err := json.Marshal(request1)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()

	wrappedHandler := appHandler(authHandler.Register)
	wrappedHandler.ServeHTTP(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("recieve: %v, expect: %v", res.Code, http.StatusInternalServerError)
	}
}

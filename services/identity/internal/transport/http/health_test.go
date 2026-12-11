package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type FakePool struct {
	err error
}

func (f FakePool) Ping(ctx context.Context) error {
	return f.err
}

func TestLiveHandler(t *testing.T) {
	pool := FakePool{}
	handler, err := NewHealthHandler(pool)
	if err != nil {
		t.Fatalf("create handler return error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	res := httptest.NewRecorder()

	handler.Live(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("recieve: %v, expect: %v", res.Code, http.StatusOK)
	}

	var response HealthResponse
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		t.Errorf("decode response error: %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("recieve: %v, expect: %v", response.Status, "ok")
	}
}

func TestReadyHandler(t *testing.T) {
	pool := FakePool{}
	handler, err := NewHealthHandler(pool)
	if err != nil {
		t.Fatalf("create handler return error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	res := httptest.NewRecorder()

	handler.Ready(res, req)

	if res.Code != http.StatusOK {
		t.Errorf("recieve: %v, expect: %v", res.Code, http.StatusOK)
	}

	var response HealthResponse
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		t.Fatalf("decode response error: %v", err)
	}

	if response.Status != "ready" {
		t.Errorf("recieve: %v, expect: %v", response.Status, "ready")
	}
}

func TestUnsuccessfulReadyHandler(t *testing.T) {
	pool := FakePool{err: errors.New("error in db pool")}
	handler, err := NewHealthHandler(pool)
	if err != nil {
		t.Fatalf("create handler return error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	res := httptest.NewRecorder()

	handler.Ready(res, req)

	if res.Code != http.StatusServiceUnavailable {
		t.Errorf("recieve: %v, expect: %v", res.Code, http.StatusServiceUnavailable)
	}

	var response HealthResponse
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		t.Fatalf("decode response error: %v", err)
	}

	if response.Status != "not ready" {
		t.Errorf("recieve: %v, expect: %v", response.Status, "not ready")
	}
}

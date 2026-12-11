package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"
)

type HealthResponse struct {
	Status string `json:"status"`
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	pool Pinger
}

func NewHealthHandler(pool Pinger) (*HealthHandler, error) {
	if pool == nil {
		return nil, errors.New("database pool is nil")
	}
	return &HealthHandler{
		pool: pool,
	}, nil
}

func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request) {

	response := HealthResponse{Status: "ok"}
	writeJSON(w, response, http.StatusOK)
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	err := h.pool.Ping(ctx)
	if err != nil {
		log.Printf("database is not ready: %v", err)

		response := HealthResponse{Status: "not ready"}
		writeJSON(w, response, http.StatusServiceUnavailable)
		return
	}
	response := HealthResponse{Status: "ready"}
	writeJSON(w, response, http.StatusOK)
}

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/auth"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/config"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/repository"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/repository/postgres"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/service"
	transport "github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/transport/http"
	"github.com/joho/godotenv"
)

const startupTimeout = 5 * time.Second

func loadConfig() (config.Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("file .env not found, use system environment variables, %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, fmt.Errorf("load config: %w", err)
	}

	return cfg, nil
}

func run() error {

	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	defer cancel()

	pool, err := repository.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("create db connections pool: %w", err)
	}
	defer pool.Close()

	healthHandler, err := transport.NewHealthHandler(pool)
	if err != nil {
		return fmt.Errorf("create health handler: %w", err)
	}

	repo, err := postgres.NewUserRepository(pool)
	if err != nil {
		return fmt.Errorf("create user repository: %w", err)
	}

	accessGenerator, err := auth.NewTokenManager([]byte(cfg.JWT.Secret), cfg.JWT.Issuer, cfg.JWT.AccessTokenTTL)
	if err != nil {
		return fmt.Errorf("create access token manager: %w", err)
	}

	serv, err := service.NewUserService(repo, accessGenerator)
	if err != nil {
		return fmt.Errorf("create user service: %w", err)
	}

	authHandler, err := transport.NewAuthHandler(serv)
	if err != nil {
		return fmt.Errorf("create user handler: %w", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health/live", healthHandler.Live)
	mux.HandleFunc("GET /health/ready", healthHandler.Ready)

	mux.Handle("POST /auth/register", transport.NewAppHandler(authHandler.Register))

	server := http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctxSignal, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve: %w", err)
		}
	case <-ctxSignal.Done():
		log.Println("start shutdown")
	}

	ctxShutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctxShutdown); err != nil {
		if closeErr := server.Close(); closeErr != nil {
			return fmt.Errorf("shutdown server: %w, close server: %w", err, closeErr)
		}
		return fmt.Errorf("shutdown server: %w", err)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

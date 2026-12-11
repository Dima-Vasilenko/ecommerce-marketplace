package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/url"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func loadConfig() (config.MigratorConfig, error) {
	if err := godotenv.Load(); err != nil {
		return config.MigratorConfig{}, fmt.Errorf("Файл .env не найден, используем системные переменные")
	}

	cfg, err := config.LoadMigrator()
	if err != nil {
		return config.MigratorConfig{}, fmt.Errorf("load config: %w", err)
	}

	return cfg, nil
}

func run() (retErr error) {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("%v", err)
	}

	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Database.User, cfg.Database.Password),
		Host:   net.JoinHostPort(cfg.Database.Host, cfg.Database.Port),
		Path:   cfg.Database.Name,
	}

	q := u.Query()
	q.Set("sslmode", cfg.Database.SSLMode)
	u.RawQuery = q.Encode()

	databaseURL := u.String()

	sourceURL := "file://migrations"

	migrator, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return fmt.Errorf("create migrator: %v", err)
	}

	defer func() {
		sourceErr, dbError := migrator.Close()
		if sourceErr != nil {
			retErr = errors.Join(retErr,
				fmt.Errorf("close migrator source: %v", sourceErr))
		}
		if dbError != nil {
			retErr = errors.Join(retErr,
				fmt.Errorf("close migrator db: %v", dbError))
		}
	}()

	errUp := migrator.Up()
	if errUp != nil {
		if errors.Is(errUp, migrate.ErrNoChange) {
			return nil
		}
		return fmt.Errorf("make up migrations: %v", errUp)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

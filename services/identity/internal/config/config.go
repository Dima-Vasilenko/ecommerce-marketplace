package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPPort        string
	ShutdownTimeout time.Duration

	Database DatabaseConfig
	JWT      JWTConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

type JWTConfig struct {
	Secret          string
	Issuer          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func loadDatabase() (DatabaseConfig, error) {
	host := strings.TrimSpace(os.Getenv("IDENTITY_DB_HOST"))
	if host == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_HOST value")
	}

	dbPort := strings.TrimSpace(os.Getenv("IDENTITY_DB_PORT"))
	if dbPort == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_PORT value")
	}

	if p, err := strconv.ParseInt(dbPort, 10, 32); err != nil || p < 1 || p > 65535 {
		return DatabaseConfig{}, fmt.Errorf("incorrect IDENTITY_DB_PORT value")
	}

	name := strings.TrimSpace(os.Getenv("IDENTITY_DB_NAME"))
	if name == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_NAME value")
	}

	user := strings.TrimSpace(os.Getenv("IDENTITY_DB_USER"))
	if user == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_USER value")
	}

	password := strings.TrimSpace(os.Getenv("IDENTITY_DB_PASSWORD"))
	if password == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_PASSWORD value")
	}

	mode := strings.TrimSpace(os.Getenv("IDENTITY_DB_SSLMODE"))
	if mode == "" {
		return DatabaseConfig{}, fmt.Errorf("epmpty IDENTITY_DB_SSLMODE value")
	}

	return DatabaseConfig{
		Host:     host,
		Port:     dbPort,
		Name:     name,
		User:     user,
		Password: password,
		SSLMode:  mode,
	}, nil
}

func loadJWT() (JWTConfig, error) {
	secret := strings.TrimSpace(os.Getenv("IDENTITY_JWT_SECRET"))
	if secret == "" {
		return JWTConfig{}, fmt.Errorf("epmpty IDENTITY_JWT_SECRET value")
	}

	if len(secret) < 32 {
		return JWTConfig{}, fmt.Errorf("incorrect IDENTITY_JWT_SECRET value")
	}

	issuer := strings.TrimSpace(os.Getenv("IDENTITY_JWT_ISSUER"))
	if issuer == "" {
		return JWTConfig{}, fmt.Errorf("epmpty IDENTITY_JWT_ISSUER value")
	}

	accessTTL, err := time.ParseDuration(os.Getenv("IDENTITY_ACCESS_TOKEN_TTL"))
	if err != nil {
		return JWTConfig{}, fmt.Errorf("incorrect IDENTITY_ACCESS_TOKEN_TTL value: %w", err)
	}

	if accessTTL <= 0 {
		return JWTConfig{}, fmt.Errorf("IDENTITY_ACCESS_TOKEN_TTL value must be positive")
	}

	refreshTTL, err := time.ParseDuration(os.Getenv("IDENTITY_REFRESH_TOKEN_TTL"))
	if err != nil {
		return JWTConfig{}, fmt.Errorf("incorrect IDENTITY_REFRESH_TOKEN_TTL value: %w", err)
	}

	if refreshTTL <= 0 {
		return JWTConfig{}, fmt.Errorf("IDENTITY_REFRESH_TOKEN_TTL value must be positive")
	}

	return JWTConfig{
		Secret:          secret,
		Issuer:          issuer,
		AccessTokenTTL:  accessTTL,
		RefreshTokenTTL: refreshTTL,
	}, nil
}

func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("IDENTITY_HTTP_PORT"))
	if port == "" {
		return Config{}, fmt.Errorf("epmpty IDENTITY_HTTP_PORT value")
	}

	if p, err := strconv.ParseInt(port, 10, 32); err != nil || p < 1 || p > 65535 {
		return Config{}, fmt.Errorf("incorrect IDENTITY_HTTP_PORT value")
	}

	shutdownTimeout, err := time.ParseDuration(os.Getenv("IDENTITY_SHUTDOWN_TIMEOUT"))
	if err != nil {
		return Config{}, fmt.Errorf("incorrect IDENTITY_SHUTDOWN_TIMEOUT value: %w", err)
	}

	if shutdownTimeout <= 0 {
		return Config{}, fmt.Errorf("IDENTITY_SHUTDOWN_TIMEOUT value must be positive")
	}

	dbConf, err := loadDatabase()
	if err != nil {
		return Config{}, fmt.Errorf("incorrect DB params: %w", err)
	}

	jwtConf, err := loadJWT()
	if err != nil {
		return Config{}, fmt.Errorf("incorrect JWT params: %w", err)
	}

	return Config{
		HTTPPort:        port,
		ShutdownTimeout: shutdownTimeout,
		Database:        dbConf,
		JWT:             jwtConf,
	}, nil
}

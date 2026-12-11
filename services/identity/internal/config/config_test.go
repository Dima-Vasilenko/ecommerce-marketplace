package config

import "testing"

func TestSuccessConfigLoad(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8081")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "5432")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err != nil {
		t.Errorf("expect success config load, err: %v", err)
	}
}

func TestEmptyPortLoad(t *testing.T) {
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "5432")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of port")
	}
}

func TestIncorrectPortLoad(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "70000")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "5432")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of port")
	}
}

func TestIncorrectPortLoadData(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "abc")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "5432")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of port")
	}
}

func TestEmptyDBPassword(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8082")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "5432")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of db password")
	}
}

func TestIncorrectDBPort(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8080")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "0")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of db port")
	}
}

func TestShortJWTSecret(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8080")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "0")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of jwt secret")
	}
}

func TestAccessTTL(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8080")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "0")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "abc")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of access ttl")
	}
}

func TestNegativeAccessTTL(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8080")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "0")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "-5m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "10s")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of access ttl")
	}
}

func TestZeroShutdownTimeout(t *testing.T) {
	t.Setenv("IDENTITY_HTTP_PORT", "8080")
	t.Setenv("IDENTITY_DB_HOST", "localhost")
	t.Setenv("IDENTITY_DB_PORT", "0")
	t.Setenv("IDENTITY_DB_NAME", "identity_db")
	t.Setenv("IDENTITY_DB_USER", "identity_user")
	t.Setenv("IDENTITY_DB_PASSWORD", "1234qweri")
	t.Setenv("IDENTITY_DB_SSLMODE", "disable")

	t.Setenv("IDENTITY_JWT_SECRET", "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4")
	t.Setenv("IDENTITY_JWT_ISSUER", "ecommerce-marketplace-identity")
	t.Setenv("IDENTITY_ACCESS_TOKEN_TTL", "15m")
	t.Setenv("IDENTITY_REFRESH_TOKEN_TTL", "168h")
	t.Setenv("IDENTITY_SHUTDOWN_TIMEOUT", "0")

	_, err := Load()
	if err == nil {
		t.Errorf("expect unsuccess load of shutdown timeout")
	}
}

package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidateGenerated(t *testing.T) {
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	manager, err := NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("creating manager: %v", err)
	}

	id := uuid.New()
	token, _, err := manager.GenerateToken(id)
	if err != nil {
		t.Fatalf("generating token: %v", err)
	}

	claims, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}

	fromID, _ := uuid.Parse(claims.Subject)
	if id != fromID {
		t.Errorf("expect: %v, get %v", id, fromID)
	}

	if claims.Issuer != "identity_service" {
		t.Errorf("expect: %v, get %v", "identity_service", claims.Issuer)
	}

	if !time.Now().Before(claims.ExpiresAt.Time) {
		t.Errorf("expiration time must be in the future")
	}
}

func TestChangedSign(t *testing.T) {
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	key2 := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4=2"
	manager, err := NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("creating manager: %v", err)
	}

	id := uuid.New()
	token, _, err := manager.GenerateToken(id)
	if err != nil {
		t.Fatalf("generating token: %v", err)
	}

	manager.secret = []byte(key2)

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Fatalf("expect error bacause of changed sign")
	}
}

func TestChangedIssuer(t *testing.T) {
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	manager, err := NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("creating manager: %v", err)
	}

	id := uuid.New()
	token, _, err := manager.GenerateToken(id)
	if err != nil {
		t.Fatalf("generating token: %v", err)
	}

	manager.issuer = "another_issuer"

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Fatalf("expect error bacause of changed issuer")
	}
}

func TestExpiredToken(t *testing.T) {
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	manager, err := NewTokenManager([]byte(key), "identity_service", time.Millisecond)
	if err != nil {
		t.Fatalf("creating manager: %v", err)
	}

	id := uuid.New()
	token, _, err := manager.GenerateToken(id)
	if err != nil {
		t.Fatalf("generating token: %v", err)
	}

	time.Sleep(time.Second)

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Fatalf("expect error bacause expiration time")
	}
}

func TestInvalidJWTstring(t *testing.T) {
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	manager, err := NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("creating manager: %v", err)
	}

	id := uuid.New()
	token, _, err := manager.GenerateToken(id)
	if err != nil {
		t.Fatalf("generating token: %v", err)
	}

	token = token + "new"

	_, err = manager.ValidateToken(token)
	if err == nil {
		t.Fatalf("expect error bacause of invalid jwt string")
	}
}

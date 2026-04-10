package security

import (
	"testing"
	"time"
)

func TestPasswordHasher(t *testing.T) {
	hasher := PasswordHasher{}
	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatalf("expected hash without error, got %v", err)
	}
	if !hasher.Verify(hash, "secret123") {
		t.Fatal("expected hash to validate original password")
	}
	if hasher.Verify(hash, "wrong") {
		t.Fatal("expected hash to reject wrong password")
	}
}

func TestJWTManagerAccessAndRefresh(t *testing.T) {
	manager := NewJWTManager("test-secret")
	access, err := manager.GenerateAccessToken("u1", "candidate", time.Minute)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}
	claims, err := manager.ParseAccessToken(access)
	if err != nil {
		t.Fatalf("failed to parse access token: %v", err)
	}
	if claims.UserID != "u1" || claims.Role != "candidate" {
		t.Fatal("access claims mismatch")
	}

	refresh, err := manager.GenerateRefreshToken("u1", "rt1", time.Minute)
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}
	refreshClaims, err := manager.ParseRefreshToken(refresh)
	if err != nil {
		t.Fatalf("failed to parse refresh token: %v", err)
	}
	if refreshClaims.UserID != "u1" || refreshClaims.TokenID != "rt1" {
		t.Fatal("refresh claims mismatch")
	}
}

package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("SuperSecret123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	ok, err := VerifyPassword("SuperSecret123!", hash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword expected true, got ok=%v err=%v", ok, err)
	}
	ok, err = VerifyPassword("WrongPassword", hash)
	if err != nil || ok {
		t.Fatalf("VerifyPassword expected false for wrong password, got ok=%v err=%v", ok, err)
	}
}

func TestJWTManagerLifecycle(t *testing.T) {
	mgr := NewJWTManager(
		"access-secret-key-at-least-32-chars",
		"refresh-secret-key-at-least-32-chars",
		15*time.Minute,
		24*time.Hour,
	)
	uid := uuid.New()
	pair, err := mgr.GeneratePair(uid, "aman@tripyaan.com", "Aman", "admin")
	if err != nil {
		t.Fatalf("GeneratePair failed: %v", err)
	}

	claims, err := mgr.ParseAccess(pair.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccess failed: %v", err)
	}
	if claims.UserID != uid || claims.Role != "admin" || claims.Type != "access" {
		t.Fatalf("unexpected access claims: %+v", claims)
	}

	if _, err := mgr.ParseRefresh(pair.AccessToken); err == nil {
		t.Fatal("expected ParseRefresh to reject access token")
	}
	if _, err := mgr.ParseAccess(pair.RefreshToken); err == nil {
		t.Fatal("expected ParseAccess to reject refresh token")
	}

	rClaims, err := mgr.ParseRefresh(pair.RefreshToken)
	if err != nil || rClaims.Type != "refresh" {
		t.Fatalf("ParseRefresh failed: %v", err)
	}
}

func TestGenerateAccessToken32(t *testing.T) {
	tok, err := GenerateAccessToken32()
	if err != nil {
		t.Fatalf("GenerateAccessToken32 failed: %v", err)
	}
	if len(tok) != 64 {
		t.Fatalf("expected 64 hex chars, got %d", len(tok))
	}
}

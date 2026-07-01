package auth

import (
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	issuer := &JWTIssuer{Secret: "test-secret", TTL: time.Hour, Issuer: "forum"}
	token, err := issuer.Issue(123, int8(2))
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if token == "" {
		t.Fatal("empty token")
	}
	claims, err := issuer.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.UserID != 123 {
		t.Errorf("user_id = %d, want 123", claims.UserID)
	}
	if claims.Role != 2 {
		t.Errorf("role = %d, want 2", claims.Role)
	}
}

func TestVerifyInvalid(t *testing.T) {
	issuer := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	if _, err := issuer.Verify("not-a-token"); err == nil {
		t.Error("verify should fail for invalid token")
	}
	if _, err := issuer.Verify(""); err == nil {
		t.Error("verify should fail for empty token")
	}
}

func TestVerifyWrongSecret(t *testing.T) {
	a := &JWTIssuer{Secret: "secret-a", TTL: time.Hour, Issuer: "forum"}
	b := &JWTIssuer{Secret: "secret-b", TTL: time.Hour, Issuer: "forum"}
	tok, _ := a.Issue(1, 0)
	if _, err := b.Verify(tok); err == nil {
		t.Error("verify should fail with wrong secret")
	}
}

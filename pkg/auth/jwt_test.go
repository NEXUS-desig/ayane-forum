package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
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

func TestVerifyRejectsWrongIssuer(t *testing.T) {
	a := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	b := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "another"}
	tok, _ := a.Issue(1, 0)
	if _, err := b.Verify(tok); err == nil {
		t.Error("verify should fail when iss does not match")
	}
	// 未配置 Issuer 时不做 iss 校验（便于本地/测试环境）
	c := &JWTIssuer{Secret: "s", TTL: time.Hour}
	if _, err := c.Verify(tok); err != nil {
		t.Errorf("verify without issuer config should pass: %v", err)
	}
}

func TestVerifyRejectsNonHS256(t *testing.T) {
	issuer := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	claims := Claims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "forum",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	// HS512 签名（同一密钥）也必须被拒绝，防止算法降级/混用
	hs512, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString([]byte("s"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issuer.Verify(hs512); err == nil {
		t.Error("HS512 token should be rejected")
	}
	// alg=none 必须被拒绝
	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issuer.Verify(none); err == nil {
		t.Error("alg=none token should be rejected")
	}
}

func TestVerifyExpired(t *testing.T) {
	issuer := &JWTIssuer{Secret: "s", TTL: -time.Minute, Issuer: "forum"}
	tok, err := issuer.Issue(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issuer.Verify(tok); err == nil {
		t.Error("expired token should be rejected")
	}
}

func TestVerifyRejectsTokenWithoutExpiry(t *testing.T) {
	issuer := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	claims := Claims{
		UserID: 1,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:   "forum",
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("s"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := issuer.Verify(tok); err == nil {
		t.Error("token without exp should be rejected")
	}
}

func TestIssueWithVersion(t *testing.T) {
	issuer := &JWTIssuer{Secret: "s", TTL: time.Hour, Issuer: "forum"}
	tok, err := issuer.IssueWithVersion(9, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := issuer.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.TokenVersion != 4 {
		t.Fatalf("version = %d, want 4", claims.TokenVersion)
	}
	if claims.Issuer != "forum" {
		t.Fatalf("issuer = %q", claims.Issuer)
	}
}

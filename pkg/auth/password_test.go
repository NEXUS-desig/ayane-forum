package auth

import "testing"

func TestHashAndVerify(t *testing.T) {
	hash, err := HashPassword("mypassword")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "mypassword" {
		t.Error("hash should differ from plaintext")
	}
	if !VerifyPassword(hash, "mypassword") {
		t.Error("verify should succeed for correct password")
	}
	if VerifyPassword(hash, "wrong") {
		t.Error("verify should fail for wrong password")
	}
}

func TestHashUniqueness(t *testing.T) {
	h1, _ := HashPassword("same")
	h2, _ := HashPassword("same")
	if h1 == h2 {
		t.Error("same password should produce different hashes")
	}
}

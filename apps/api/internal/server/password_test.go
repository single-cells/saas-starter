package server

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	hash, err := hashPassword("a-secure-password")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword("a-secure-password", hash) {
		t.Fatal("expected password to verify")
	}
	if verifyPassword("wrong-password", hash) {
		t.Fatal("wrong password must not verify")
	}
}

func TestTokenHashStable(t *testing.T) {
	if tokenHash("token") != tokenHash("token") {
		t.Fatal("token hash must be stable")
	}
	if tokenHash("token") == tokenHash("other") {
		t.Fatal("different tokens must have different hashes")
	}
}

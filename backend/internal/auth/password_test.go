package auth

import "testing"

func TestHashPasswordRejectsShort(t *testing.T) {
	_, err := HashPassword("short")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHashPasswordAndVerify(t *testing.T) {
	const pw = "password10"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	if hash == pw || hash == "" {
		t.Fatalf("hash stored plaintext or empty: %q", hash)
	}
	if !VerifyPassword(hash, pw) {
		t.Fatal("verify failed for matching password")
	}
	if VerifyPassword(hash, "password11") {
		t.Fatal("verify succeeded for wrong password")
	}
	if VerifyPassword("not-a-hash", pw) {
		t.Fatal("verify succeeded for garbage hash")
	}
}

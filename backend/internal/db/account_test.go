package db_test

import (
	"testing"
	"time"

	"github.com/Elliot727/pip-backend/internal/auth"
	"github.com/Elliot727/pip-backend/internal/db"
)

func TestCreateAccountDuplicateHandle(t *testing.T) {
	database := db.OpenTest(t)
	now := time.Unix(1_700_000_000, 0)
	hash, err := auth.HashPassword("password10")
	if err != nil {
		t.Fatal(err)
	}
	first, err := database.CreateAccount("Alice", "a@example.com", hash, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Handle != "Alice" || first.ID == "" {
		t.Fatalf("account %+v", first)
	}
	_, err = database.CreateAccount("alice", "", hash, now)
	if err != db.ErrHandleTaken {
		t.Fatalf("err %v, want ErrHandleTaken", err)
	}
	got, err := database.GetAccountByHandle("ALICE")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != first.ID || got.Email != "a@example.com" {
		t.Fatalf("lookup %+v", got)
	}
}

func TestSessionStoresHashNotPlaintext(t *testing.T) {
	database := db.OpenTest(t)
	now := time.Unix(1_700_000_000, 0)
	hash, err := auth.HashPassword("password10")
	if err != nil {
		t.Fatal(err)
	}
	acct, err := database.CreateAccount("bob", "", hash, now)
	if err != nil {
		t.Fatal(err)
	}
	plain, tokenHash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := database.CreateSession(db.Session{
		TokenHash: tokenHash,
		AccountID: acct.ID,
		CreatedAt: now.Unix(),
		ExpiresAt: now.Add(time.Hour).Unix(),
		LastSeen:  now.Unix(),
	}); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := database.QueryRow(`SELECT token_hash FROM session WHERE account_id=$1`, acct.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == plain {
		t.Fatal("session stored plaintext token")
	}
	if stored != tokenHash {
		t.Fatalf("stored %q, want hash %q", stored, tokenHash)
	}
	sess, err := database.GetSession(tokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if sess.AccountID != acct.ID {
		t.Fatalf("session %+v", sess)
	}
	if err := database.DeleteSession(tokenHash); err != nil {
		t.Fatal(err)
	}
	if _, err := database.GetSession(tokenHash); err != db.ErrSessionNotFound {
		t.Fatalf("err %v, want ErrSessionNotFound", err)
	}
}

func TestPasswordHashNotEqualToPassword(t *testing.T) {
	database := db.OpenTest(t)
	const pw = "password10"
	hash, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	acct, err := database.CreateAccount("carol", "", hash, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := database.QueryRow(`SELECT password_hash FROM account WHERE id=$1`, acct.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == pw || stored == "" {
		t.Fatal("password stored in plain text")
	}
	if stored != hash {
		t.Fatalf("stored %q", stored)
	}
}

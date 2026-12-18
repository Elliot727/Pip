package db_test

import (
	"errors"
	"testing"

	"github.com/Elliot727/pip-backend/internal/db"
)

func TestValidateHandle(t *testing.T) {
	ok := []string{"maya", "Bob_1", "abc", "aaaaaaaaaaaaaaaaaaaa"}
	for _, h := range ok {
		if err := db.ValidateHandle(h); err != nil {
			t.Errorf("%q: %v", h, err)
		}
	}
	invalid := []string{"", "ab", "a-b", "has space", "aaaaaaaaaaaaaaaaaaaaa", "bob!"}
	for _, h := range invalid {
		if err := db.ValidateHandle(h); !errors.Is(err, db.ErrHandleInvalid) {
			t.Errorf("%q err %v, want ErrHandleInvalid", h, err)
		}
	}
	reserved := []string{"pip", "Admin", "SYSTEM", "staff", "random", "basic"}
	for _, h := range reserved {
		if err := db.ValidateHandle(h); !errors.Is(err, db.ErrHandleReserved) {
			t.Errorf("%q err %v, want ErrHandleReserved", h, err)
		}
	}
}

func TestNormalizeCountryAndAvatar(t *testing.T) {
	c, err := db.NormalizeCountry(" gb ")
	if err != nil || c != "GB" {
		t.Fatalf("country %q %v", c, err)
	}
	c, err = db.NormalizeCountry("")
	if err != nil || c != "" {
		t.Fatalf("empty country %q %v", c, err)
	}
	if _, err := db.NormalizeCountry("GBR"); !errors.Is(err, db.ErrCountryInvalid) {
		t.Fatalf("gbr %v", err)
	}
	a, err := db.NormalizeAvatarID("blot")
	if err != nil || a != "blot" {
		t.Fatalf("avatar %q %v", a, err)
	}
	if _, err := db.NormalizeAvatarID("upload.png"); !errors.Is(err, db.ErrAvatarInvalid) {
		t.Fatalf("upload %v", err)
	}
}

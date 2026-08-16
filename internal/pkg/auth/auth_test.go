package auth

import (
	"testing"
	"time"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "" || hash == "secret" {
		t.Fatalf("HashPassword() returned invalid hash %q", hash)
	}
	if !CheckPassword(hash, "secret") {
		t.Fatal("CheckPassword() did not accept the correct password")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("CheckPassword() accepted an incorrect password")
	}
}

func TestCheckSeededBcryptHashes(t *testing.T) {
	cases := []struct {
		name     string
		hash     string
		password string
	}{
		{"teacher", "$2y$10$Oq1MgkLtylia1Wy685XFeuNu8NL5cxOmER.cMldU/BCIO1RXTgDrG", "teacher123"},
		{"student", "$2y$10$o5QpxAL/iFWGgkZ42lDsa.QfbW5Q5k1D8s6zmCLbWvFV37iyYhbpe", "student123"},
		{"student2", "$2y$10$0CxizPnaDYFGI7wm8BPAWe40Se5aOrjldtO.J7sy/x2fxslLU8/fi", "student2123"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !CheckPassword(tc.hash, tc.password) {
				t.Fatalf("seeded bcrypt hash for %s was not accepted", tc.name)
			}
		})
	}
}

func TestTokenManagerIssueAndParse(t *testing.T) {
	manager := NewTokenManager("test-secret", time.Hour)
	raw, err := manager.Issue(42, "teacher", "teacher")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims, err := manager.Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != 42 || claims.Username != "teacher" || claims.Role != "teacher" {
		t.Fatalf("Parse() returned unexpected claims: %#v", claims)
	}
}

func TestTokenManagerRejectsWrongSecret(t *testing.T) {
	manager := NewTokenManager("right-secret", time.Hour)
	raw, err := manager.Issue(1, "student", "student")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	other := NewTokenManager("wrong-secret", time.Hour)
	if _, err := other.Parse(raw); err == nil {
		t.Fatal("Parse() accepted a token signed with a different secret")
	}
}

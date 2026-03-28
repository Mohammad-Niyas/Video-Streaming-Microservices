package service

import (
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	password := "my_secret_password"

	// Test Hashing
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == "" {
		t.Fatal("Hash should not be empty")
	}

	if hash == password {
		t.Fatal("Hash should not be equal to plain password")
	}

	// Test Correct Password
	if !CheckPassword(password, hash) {
		t.Error("Passwords should match")
	}

	// Test Wrong Password
	if CheckPassword("wrong_password", hash) {
		t.Error("Passwords should NOT match")
	}
}

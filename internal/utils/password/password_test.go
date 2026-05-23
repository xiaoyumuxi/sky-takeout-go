package password

import (
	"testing"
)

func TestEncode(t *testing.T) {
	encoded, err := Encode("123456")
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if encoded == "" {
		t.Fatal("encoded password should not be empty")
	}
	if encoded == "123456" {
		t.Fatal("encoded password should not be plaintext")
	}
}

func TestMatchesValid(t *testing.T) {
	encoded, err := Encode("myPassword123")
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	if !Matches("myPassword123", encoded) {
		t.Error("Matches should return true for correct password")
	}
}

func TestMatchesInvalid(t *testing.T) {
	encoded, err := Encode("correctPassword")
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	if Matches("wrongPassword", encoded) {
		t.Error("Matches should return false for incorrect password")
	}
}

func TestMatchesEmpty(t *testing.T) {
	encoded, err := Encode("password")
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	if Matches("", encoded) {
		t.Error("Matches should return false for empty password")
	}
}

func TestEncodeDifferentEachTime(t *testing.T) {
	encoded1, _ := Encode("samePassword")
	encoded2, _ := Encode("samePassword")

	if encoded1 == encoded2 {
		t.Error("bcrypt should produce different hashes each time due to random salt")
	}

	if !Matches("samePassword", encoded1) {
		t.Error("encoded1 should match")
	}
	if !Matches("samePassword", encoded2) {
		t.Error("encoded2 should match")
	}
}

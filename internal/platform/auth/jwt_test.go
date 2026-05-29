package auth

import "testing"

func newTestManager() *Manager { return NewManager("test-secret") }

func TestGenerateAndParseEmployeeToken(t *testing.T) {
	m := newTestManager()

	tokenString, err := m.GenerateEmployeeToken(1, "admin")
	if err != nil {
		t.Fatalf("GenerateEmployeeToken failed: %v", err)
	}
	if tokenString == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := m.ParseEmployeeToken(tokenString)
	if err != nil {
		t.Fatalf("ParseEmployeeToken failed: %v", err)
	}
	if claims.EmployeeID != 1 {
		t.Errorf("expected EmployeeID 1, got %d", claims.EmployeeID)
	}
	if claims.Username != "admin" {
		t.Errorf("expected Username 'admin', got '%s'", claims.Username)
	}
}

func TestGenerateAndParseUserToken(t *testing.T) {
	m := newTestManager()

	tokenString, err := m.GenerateUserToken(100, "mock_openid")
	if err != nil {
		t.Fatalf("GenerateUserToken failed: %v", err)
	}
	if tokenString == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := m.ParseUserToken(tokenString)
	if err != nil {
		t.Fatalf("ParseUserToken failed: %v", err)
	}
	if claims.UserID != 100 {
		t.Errorf("expected UserID 100, got %d", claims.UserID)
	}
	if claims.OpenID != "mock_openid" {
		t.Errorf("expected OpenID 'mock_openid', got '%s'", claims.OpenID)
	}
}

func TestParseInvalidToken(t *testing.T) {
	m := newTestManager()
	if _, err := m.ParseEmployeeToken("invalid.token.string"); err == nil {
		t.Error("expected error for invalid token")
	}
	if _, err := m.ParseUserToken("invalid.token.string"); err == nil {
		t.Error("expected error for invalid token")
	}
}

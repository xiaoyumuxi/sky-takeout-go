package jwt

import (
	"testing"
)

func TestGenerateAndParseToken(t *testing.T) {
	tokenString, err := GenerateToken(1, "admin")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if tokenString == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := ParseToken(tokenString)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.EmployeeID != 1 {
		t.Errorf("expected EmployeeID 1, got %d", claims.EmployeeID)
	}
	if claims.Username != "admin" {
		t.Errorf("expected Username 'admin', got '%s'", claims.Username)
	}
}

func TestGenerateAndParseUserToken(t *testing.T) {
	tokenString, err := GenerateUserToken(100, "mock_openid")
	if err != nil {
		t.Fatalf("GenerateUserToken failed: %v", err)
	}
	if tokenString == "" {
		t.Fatal("token should not be empty")
	}

	claims, err := ParseUserToken(tokenString)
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
	_, err := ParseToken("invalid.token.string")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestParseUserInvalidToken(t *testing.T) {
	_, err := ParseUserToken("invalid.token.string")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestCrossParseUserTokenAsAdmin(t *testing.T) {
	userToken, err := GenerateUserToken(100, "openid")
	if err != nil {
		t.Fatalf("GenerateUserToken failed: %v", err)
	}

	claims, err := ParseToken(userToken)
	if err != nil {
		t.Fatalf("ParseToken should not fail on a valid JWT, even with different claim fields: %v", err)
	}
	if claims.EmployeeID != 0 || claims.Username != "" {
		t.Errorf("custom fields from UserClaims should not map to Claims fields")
	}
}

func TestCrossParseAdminTokenAsUser(t *testing.T) {
	adminToken, err := GenerateToken(1, "admin")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	claims, err := ParseUserToken(adminToken)
	if err != nil {
		t.Fatalf("ParseUserToken should not fail on a valid JWT, even with different claim fields: %v", err)
	}
	if claims.UserID != 0 || claims.OpenID != "" {
		t.Errorf("custom fields from Claims should not map to UserClaims fields")
	}
}

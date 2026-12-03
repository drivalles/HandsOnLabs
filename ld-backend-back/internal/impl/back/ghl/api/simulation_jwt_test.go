package ldghlapi_test

import (
	"ld-backend/internal/impl/back/ghl/api"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestCreateCompanyToken(t *testing.T) {
	agency := "test-agency-123"

	token, err := ldghlapi.CreateCompanyToken(agency)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == nil {
		t.Fatalf("expected token to not be nil")
	}

	if token.Method.Alg() != "HS256" {
		t.Errorf("expected algorithm HS256, got %s", token.Method.Alg())
	}

	claims, ok := token.Claims.(ldghlapi.GhlApiServerClaims)
	if !ok {
		t.Fatalf("expected claims to be api.GhlApiServerClaims, got %T", token.Claims)
	}

	if claims.UserType != "admin" {
		t.Errorf("expected UserType 'admin', got %s", claims.UserType)
	}

	if claims.Issuer != "ghl-api-mock-server" {
		t.Errorf("expected Issuer 'ghl-api-mock-server', got %s", claims.Issuer)
	}

	if claims.Subject != agency {
		t.Errorf("expected Subject %s, got %s", agency, claims.Subject)
	}

	if claims.ID != agency {
		t.Errorf("expected ID %s, got %s", agency, claims.ID)
	}

	if len(claims.Audience) != 1 || claims.Audience[0] != "ghl-api-mock-company" {
		t.Errorf("expected Audience ['ghl-api-mock-company'], got %v", claims.Audience)
	}

	if claims.ExpiresAt == nil {
		t.Errorf("expected ExpiresAt to be set")
	}

	if claims.IssuedAt == nil {
		t.Errorf("expected IssuedAt to be set")
	}

	if claims.NotBefore == nil {
		t.Errorf("expected NotBefore to be set")
	}

	// Verify that expiration is approximately 24 hours from now
	expectedExpiry := time.Now().Add(24 * time.Hour)
	if claims.ExpiresAt.Time.After(expectedExpiry.Add(10*time.Second)) ||
		claims.ExpiresAt.Time.Before(expectedExpiry.Add(-10*time.Second)) {
		t.Errorf("expected ExpiresAt to be approximately 24 hours from now, got %v", claims.ExpiresAt.Time)
	}
}

func TestCreateCompanyTokenWithDifferentAgencies(t *testing.T) {
	agencies := []string{"agency-1", "agency-2", "test-agency", ""}

	for _, agency := range agencies {
		token, err := ldghlapi.CreateCompanyToken(agency)

		if err != nil {
			t.Fatalf("for agency %s: expected no error, got %v", agency, err)
		}

		claims, _ := token.Claims.(ldghlapi.GhlApiServerClaims)
		if claims.Subject != agency {
			t.Errorf("for agency %s: expected Subject %s, got %s", agency, agency, claims.Subject)
		}

		if claims.ID != agency {
			t.Errorf("for agency %s: expected ID %s, got %s", agency, agency, claims.ID)
		}
	}
}

func TestCreateLocationToken(t *testing.T) {
	locationId := "loc-456-xyz"

	token, err := ldghlapi.CreateLocationToken(locationId)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == nil {
		t.Fatalf("expected token to not be nil")
	}

	if token.Method.Alg() != "HS256" {
		t.Errorf("expected algorithm HS256, got %s", token.Method.Alg())
	}

	claims, ok := token.Claims.(ldghlapi.GhlApiServerClaims)
	if !ok {
		t.Fatalf("expected claims to be api.GhlApiServerClaims, got %T", token.Claims)
	}

	if claims.UserType != "user" {
		t.Errorf("expected UserType 'user', got %s", claims.UserType)
	}

	if claims.Issuer != "ghl-api-mock-server" {
		t.Errorf("expected Issuer 'ghl-api-mock-server', got %s", claims.Issuer)
	}

	if claims.Subject != locationId {
		t.Errorf("expected Subject %s, got %s", locationId, claims.Subject)
	}

	if claims.ID != locationId {
		t.Errorf("expected ID %s, got %s", locationId, claims.ID)
	}

	expectedAudience := "ghl-api-mock-location:" + locationId
	if len(claims.Audience) != 1 || claims.Audience[0] != expectedAudience {
		t.Errorf("expected Audience [%s], got %v", expectedAudience, claims.Audience)
	}

	if claims.ExpiresAt == nil {
		t.Errorf("expected ExpiresAt to be set")
	}

	if claims.IssuedAt == nil {
		t.Errorf("expected IssuedAt to be set")
	}

	if claims.NotBefore == nil {
		t.Errorf("expected NotBefore to be set")
	}

	// Verify that expiration is approximately 24 hours from now
	expectedExpiry := time.Now().Add(24 * time.Hour)
	if claims.ExpiresAt.Time.After(expectedExpiry.Add(10*time.Second)) ||
		claims.ExpiresAt.Time.Before(expectedExpiry.Add(-10*time.Second)) {
		t.Errorf("expected ExpiresAt to be approximately 24 hours from now, got %v", claims.ExpiresAt.Time)
	}
}

func TestCreateLocationTokenWithDifferentLocations(t *testing.T) {
	locations := []string{"location-1", "location-2", "test-location", ""}

	for _, locationId := range locations {
		token, err := ldghlapi.CreateLocationToken(locationId)

		if err != nil {
			t.Fatalf("for location %s: expected no error, got %v", locationId, err)
		}

		claims, _ := token.Claims.(ldghlapi.GhlApiServerClaims)
		if claims.Subject != locationId {
			t.Errorf("for location %s: expected Subject %s, got %s", locationId, locationId, claims.Subject)
		}

		if claims.ID != locationId {
			t.Errorf("for location %s: expected ID %s, got %s", locationId, locationId, claims.ID)
		}

		expectedAudience := "ghl-api-mock-location:" + locationId
		if claims.Audience[0] != expectedAudience {
			t.Errorf("for location %s: expected Audience %s, got %s", locationId, expectedAudience, claims.Audience[0])
		}
	}
}

func TestSignedToken(t *testing.T) {
	agency := "test-agency"
	key := "test-secret-key"

	token, _ := ldghlapi.CreateCompanyToken(agency)
	signedString, err := ldghlapi.SignedToken(token, key)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if signedString == "" {
		t.Fatalf("expected signed token string to not be empty")
	}

	// Verify the format of JWT (should have 3 parts separated by dots)
	parts := strings.Split(signedString, ".")
	if len(parts) != 3 {
		t.Errorf("expected JWT to have 3 parts, got %d", len(parts))
	}
}

func TestSignedTokenWithDifferentKeys(t *testing.T) {
	agency := "test-agency"
	keys := []string{"key1", "key2", "secret", ""}

	for _, key := range keys {
		token, _ := ldghlapi.CreateCompanyToken(agency)
		signedString, err := ldghlapi.SignedToken(token, key)

		if err != nil {
			t.Fatalf("for key %s: expected no error, got %v", key, err)
		}

		if signedString == "" {
			t.Fatalf("for key %s: expected signed token string to not be empty", key)
		}
	}
}

func TestSignedTokenVerification(t *testing.T) {
	agency := "test-agency"
	key := "test-secret-key"

	token, _ := ldghlapi.CreateCompanyToken(agency)
	signedString, _ := ldghlapi.SignedToken(token, key)

	// Parse the signed token back and verify claims
	parsedToken, err := jwt.ParseWithClaims(signedString, &ldghlapi.GhlApiServerClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(key), nil
	})

	if err != nil {
		t.Fatalf("expected no error parsing signed token, got %v", err)
	}

	if !parsedToken.Valid {
		t.Fatalf("expected parsed token to be valid")
	}

	claims, ok := parsedToken.Claims.(*ldghlapi.GhlApiServerClaims)
	if !ok {
		t.Fatalf("expected claims to be api.GhlApiServerClaims")
	}

	if claims.Subject != agency {
		t.Errorf("expected Subject %s, got %s", agency, claims.Subject)
	}
}

func TestSignedTokenWithWrongKey(t *testing.T) {
	agency := "test-agency"
	key := "test-secret-key"
	wrongKey := "wrong-key"

	token, _ := ldghlapi.CreateCompanyToken(agency)
	signedString, _ := ldghlapi.SignedToken(token, key)

	// Try to parse with wrong key
	_, err := jwt.ParseWithClaims(signedString, &ldghlapi.GhlApiServerClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(wrongKey), nil
	})

	if err == nil {
		t.Fatalf("expected error when parsing with wrong key, got nil")
	}
}

func TestSignedTokenEmptyKey(t *testing.T) {
	agency := "test-agency"
	key := ""

	token, _ := ldghlapi.CreateCompanyToken(agency)
	signedString, err := ldghlapi.SignedToken(token, key)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if signedString == "" {
		t.Fatalf("expected signed token string to not be empty")
	}

	// Verify the format
	parts := strings.Split(signedString, ".")
	if len(parts) != 3 {
		t.Errorf("expected JWT to have 3 parts, got %d", len(parts))
	}
}

func TestCompanyTokenVsLocationToken(t *testing.T) {
	agency := "test-agency"
	locationId := "test-location"

	companyToken, _ := ldghlapi.CreateCompanyToken(agency)
	locationToken, _ := ldghlapi.CreateLocationToken(locationId)

	companyClaims := companyToken.Claims.(ldghlapi.GhlApiServerClaims)
	locationClaims := locationToken.Claims.(ldghlapi.GhlApiServerClaims)

	// Company token should have admin userType
	if companyClaims.UserType != "admin" {
		t.Errorf("expected company token UserType 'admin', got %s", companyClaims.UserType)
	}

	// Location token should have user userType
	if locationClaims.UserType != "user" {
		t.Errorf("expected location token UserType 'user', got %s", locationClaims.UserType)
	}

	// Company token audience
	if companyClaims.Audience[0] != "ghl-api-mock-company" {
		t.Errorf("expected company token audience 'ghl-api-mock-company'")
	}

	// Location token audience should include location ID
	if !strings.Contains(locationClaims.Audience[0], locationId) {
		t.Errorf("expected location token audience to contain location ID")
	}
}

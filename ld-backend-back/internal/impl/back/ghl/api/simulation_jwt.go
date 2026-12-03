package ldghlapi

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type ghlApiServerClaims struct {
	UserType string `json:"userType"`
	jwt.RegisteredClaims
}

func CreateCompanyToken(agency string) (*jwt.Token, error) {
	// create claims with multiple fields populated
	claims := ghlApiServerClaims{
		"admin",
		jwt.RegisteredClaims{
			// a usual scenario is to set the expiration time relative to the current time
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "ghl-api-mock-server",
			Subject:   agency,
			ID:        agency,
			Audience:  []string{"ghl-api-mock-company"},
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims), nil
}

func CreateLocationToken(locationId string) (*jwt.Token, error) {
	// create claims with multiple fields populated
	claims := ghlApiServerClaims{
		"user",
		jwt.RegisteredClaims{
			// a usual scenario is to set the expiration time relative to the current time
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "ghl-api-mock-server",
			Subject:   locationId,
			ID:        locationId,
			Audience:  []string{"ghl-api-mock-location:" + locationId},
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims), nil
}

func SignedToken(token *jwt.Token, key string) (string, error) {
	signingKey := []byte(key)
	return token.SignedString(signingKey)
}

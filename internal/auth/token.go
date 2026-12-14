// Package auth creates and checks the signed login tokens (JWT) used by the API.
package auth

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// tokenLifetime is how long a login token stays valid.
const tokenLifetime = time.Hour

// Claims are the values stored inside a token.
// The user ID is kept in the standard "sub" (subject) claim, and the role in "role".
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// CreateToken builds a signed token for a user with the given ID and role.
func CreateToken(userID int64, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
		},
	}

	// Sign with HMAC-SHA256 using the secret key.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret())
}

// ParseToken checks a token's signature, algorithm and expiry, and returns its claims.
// It returns an error if the token is malformed, tampered with, expired, or uses another algorithm.
func ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(t *jwt.Token) (interface{}, error) { return secret(), nil },
		// Accept only HS256, so an attacker cannot switch the signing method.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token is not valid")
	}
	return claims, nil
}

// secret returns the key used to sign tokens.
// Set the JWT_SECRET environment variable in real use; the fallback is for local testing only.
func secret() []byte {
	if s := os.Getenv("JWT_SECRET"); s != "" {
		return []byte(s)
	}
	return []byte("local-dev-secret-change-me")
}

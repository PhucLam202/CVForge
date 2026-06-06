package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	// AccessToken is short-lived and is used to access protected API routes.
	AccessToken TokenType = "access"
	// RefreshToken is longer-lived and is used only to request a new access token.
	RefreshToken TokenType = "refresh"
)

// Claims is the custom JWT payload used by this API. RegisteredClaims provides
// standard fields like subject, expiry, issued-at, and token ID.
type Claims struct {
	UserID uuid.UUID `json:"userId"`
	Type   TokenType `json:"type"`
	jwt.RegisteredClaims
}

// Sign creates a signed JWT for the given user and token type.
func Sign(userID uuid.UUID, tokenType TokenType, secret string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Type:   tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        uuid.NewString(),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Parse validates a JWT and ensures it is the expected token type. This prevents
// accidentally using a refresh token as an access token.
func Parse(token string, secret string, expectedType TokenType) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !parsed.Valid || claims.Type != expectedType {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

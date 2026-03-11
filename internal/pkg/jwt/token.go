package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims — payload JWT токена.
type Claims struct {
	jwt.RegisteredClaims
}

type Client struct {
	secret []byte
	ttl    time.Duration
}

func NewClient(secret string, ttl time.Duration) *Client {
	return &Client{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (c *Client) Sign(userID uuid.UUID, email string) (string, error) {
	now := time.Now()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(c.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(c.secret)
	if err != nil {
		return "", fmt.Errorf("jwt sign: %w", err)
	}
	return signed, nil
}

func (c *Client) Verify(tokenStr string) (uuid.UUID, error) {
	var claims Claims

	token, err := jwt.ParseWithClaims(tokenStr, &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return c.secret, nil
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("jwt verify: %w", err)
	}
	if !token.Valid {
		return uuid.Nil, fmt.Errorf("jwt token is invalid")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, fmt.Errorf("jwt invalid subject: %w", err)
	}

	return userID, nil
}

package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UID  string `json:"uid"`
	Role string `json:"role"`

	jwt.RegisteredClaims
}

type JWTManager struct {
	secret   string
	tokenTTL time.Duration
}

func New(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{
		secret:   secret,
		tokenTTL: ttl,
	}
}

func (m *JWTManager) Generate(userID, role string) (string, error) {
	claims := Claims{
		UID:  userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.tokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(m.secret))
}

// Checks if token is valid
func (m *JWTManager) VerifyToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&Claims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				_, _, fname := tracer.Trace()
				return nil, fmt.Errorf("%s: unexpected signing method: %v", fname, token.Header["alg"])
			}
			return []byte(m.secret), nil
		})

	if err != nil || !token.Valid {
		_, _, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: invalid token: %w", fname, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	if time.Now().After(claims.ExpiresAt.Time) {
		return nil, errors.New("expired")
	}

	return claims, nil
}

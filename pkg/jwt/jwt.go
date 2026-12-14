package jwtx_test

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")
	ErrInvalidClaims           = errors.New("invalid token claims")
	ErrTokenExpired            = errors.New("token expired")
	ErrTokenMalformed          = errors.New("token malformed")
	ErrTokenSignature          = errors.New("token signature invalid")
	ErrTokenIssuer             = errors.New("token issuer invalid")
	ErrTokenInvalid            = errors.New("token invalid")
)

type JWT[T any] struct {
	secretKey []byte
	issuer    string
	expire    time.Duration
}

func New[T any](secretKey []byte, issuer string, expire time.Duration) *JWT[T] {
	return &JWT[T]{
		secretKey: secretKey,
		issuer:    issuer,
		expire:    expire,
	}
}

type CustomClaims[T any] struct {
	Payload T `json:"payload"`
	jwt.RegisteredClaims
}

func (j *JWT[T]) Generate(payload T) (string, error) {
	now := time.Now()

	claims := CustomClaims[T]{
		payload,
		jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.expire)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *JWT[T]) Parse(tokenString string) (*T, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims[T]{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: alg=%s", ErrUnexpectedSigningMethod, t.Header["alg"])
		}
		return j.secretKey, nil
	},
		jwt.WithIssuer(j.issuer),
	)

	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, ErrTokenMalformed
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, ErrTokenSignature
		case errors.Is(err, jwt.ErrTokenInvalidIssuer):
			return nil, ErrTokenIssuer
		default:
			return nil, fmt.Errorf("%w: %w", ErrTokenInvalid, err)
		}
	}

	claims, ok := token.Claims.(*CustomClaims[T])
	if !ok {
		return nil, ErrInvalidClaims
	}
	if !token.Valid {
		return nil, ErrTokenInvalid
	}

	return &claims.Payload, nil
}

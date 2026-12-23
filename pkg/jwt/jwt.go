package jwt

import (
	"errors"
	"fmt"
	"time"
	"uuid"

	jwtv5 "github.com/golang-jwt/jwt/v5"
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
	jwtv5.RegisteredClaims
}

func (j *JWT[T]) Generate(payload T) (string, error) {
	now := time.Now()

	claims := CustomClaims[T]{
		payload,
		jwtv5.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(j.expire)),
			ID:        uuid.New().String(),
		},
	}

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *JWT[T]) Parse(tokenString string) (*T, error) {
	if tokenString == "" {
		return nil, ErrTokenInvalid
	}

	token, err := jwtv5.ParseWithClaims(tokenString, &CustomClaims[T]{}, func(t *jwtv5.Token) (any, error) {
		if _, ok := t.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: alg=%s", ErrUnexpectedSigningMethod, t.Header["alg"])
		}
		return j.secretKey, nil
	},
		jwtv5.WithIssuer(j.issuer),
	)

	if err != nil {
		switch {
		case errors.Is(err, jwtv5.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwtv5.ErrTokenMalformed):
			return nil, ErrTokenMalformed
		case errors.Is(err, jwtv5.ErrTokenSignatureInvalid):
			return nil, ErrTokenSignature
		case errors.Is(err, jwtv5.ErrTokenInvalidIssuer):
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

package token_manager

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lorsanstand/gontrol/internal/hub"
)

type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(secret []byte, accessTokenTTL, refreshTokenTTL time.Duration) *TokenManager {
	return &TokenManager{secret: secret, accessTTL: accessTokenTTL, refreshTTL: refreshTokenTTL}
}

// CreateAccessToken создает access JWT token для авторизации пользователя.
// Внутри него ложится id токена.
func (t *TokenManager) CreateAccessToken(id uuid.UUID) (string, error) {
	currTime := time.Now()

	claims := jwt.RegisteredClaims{
		Issuer:    hub.AppName,
		Subject:   id.String(),
		IssuedAt:  jwt.NewNumericDate(currTime),
		ExpiresAt: jwt.NewNumericDate(currTime.Add(t.accessTTL)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(t.secret)
}

func (t *TokenManager) keyFunc() jwt.Keyfunc {
	return func(_ *jwt.Token) (any, error) { return t.secret, nil }
}

// VerifyAccessToken верифицирует токен, и возвращает id пользователя.
// Если токен истек, возвращает ErrTokenExpired.
// Если токен не валиден, возвращает ErrInvalidToken.
func (t *TokenManager) VerifyAccessToken(accessToken string) (uuid.UUID, error) {
	token, err := jwt.Parse(
		accessToken,
		t.keyFunc(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
		jwt.WithIssuer(hub.AppName),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return uuid.UUID{}, ErrTokenExpired
		}
		return uuid.UUID{}, fmt.Errorf("parse token: %w", err)
	}

	if !token.Valid {
		return uuid.UUID{}, ErrInvalidToken
	}

	idStr, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, ErrInvalidToken
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.UUID{}, ErrInvalidToken
	}

	return id, nil
}

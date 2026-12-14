package services

import (
	"ai-classroom/backend/monitoring"
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	Secret string
}

func NewJWTService(secret string) *JWTService {
	return &JWTService{
		Secret: secret,
	}
}

type Claims struct {
	UserID         int64  `json:"user_id"`
	Role           string `json:"role"`
	SessionVersion int64  `json:"session_version"`
	jwt.RegisteredClaims
}

func (s *JWTService) GenerateToken(
	ctx context.Context,
	userID int64,
	role string,
	sessionVersion int64,
) (result string, spanErr error) {
	_, span := monitoring.StartSpan(ctx, "Auth.GenerateJWT")
	defer func() {
		monitoring.EndSpan(span, spanErr)
	}()

	now := time.Now()

	claims := Claims{
		UserID:         userID,
		Role:           role,
		SessionVersion: sessionVersion,

		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(
				now.Add(24 * time.Hour),
			),
			IssuedAt: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString([]byte(s.Secret))
}

func (s *JWTService) ValidateToken(
	ctx context.Context,
	tokenString string,
) (result *Claims, spanErr error) {
	_, span := monitoring.StartSpan(ctx, "Auth.ValidateJWT")
	defer func() {
		monitoring.EndSpan(span, spanErr)
	}()

	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}

			return []byte(s.Secret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

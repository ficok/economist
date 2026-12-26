package httpx

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenService(secret string) (*TokenService, error) {
	secretBytes := []byte(secret)
	if len(secretBytes) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 bytes")
	}

	return &TokenService{
		ttl:    time.Hour,
		secret: secretBytes,
	}, nil
}

func (s *TokenService) IssueAccessToken(ctx context.Context, userID int64) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "economist-api",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

func (s *TokenService) ValidateAccessToken(ctx context.Context, token string) (bool, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("economist-api"),
		jwt.WithExpirationRequired())
	if err != nil {
		return false, fmt.Errorf("validate access token: %w", err)
	}

	if claims.ExpiresAt.Time.Compare(time.Now()) != 1 {
		return false, errors.New("token expired")
	}

	return true, nil
}

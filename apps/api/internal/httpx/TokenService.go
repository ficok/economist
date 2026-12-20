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

func NewTokenService() *TokenService {
	return &TokenService{
		ttl:    time.Hour,
		secret: []byte("b5206d884ae6bcdb6ed16dbcd0f986e10c564680add0148368fb0dd65b4904a8"),
	}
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
		fmt.Println(fmt.Errorf("token parsing: %w", err))
		return false, err
	}

	if claims.ExpiresAt.Time.Compare(time.Now()) != 1 {
		err = errors.New("token expired")
		fmt.Println(fmt.Errorf("token parsing: %w", err))
		return false, err
	}

	return true, nil
}

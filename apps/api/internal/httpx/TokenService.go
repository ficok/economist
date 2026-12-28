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

type SessionIdentity struct {
	UserID   int64
	PersonID *int64
}

type accessTokenClaims struct {
	jwt.RegisteredClaims
	PersonID *int64 `json:"person_id,omitempty"`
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

func (s *TokenService) IssueAccessToken(ctx context.Context, identity SessionIdentity) (string, error) {
	now := time.Now()
	claims := accessTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(identity.UserID, 10),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "economist-api",
		},
		PersonID: identity.PersonID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(s.secret))
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

func (s *TokenService) ValidateAccessToken(ctx context.Context, token string) (SessionIdentity, error) {
	var claims accessTokenClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("economist-api"),
		jwt.WithExpirationRequired())
	if err != nil {
		return SessionIdentity{}, fmt.Errorf("validate access token: %w", err)
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 32)
	if err != nil || userID <= 0 {
		return SessionIdentity{}, errors.New("invalid token subject")
	}

	return SessionIdentity{UserID: userID, PersonID: claims.PersonID}, nil
}

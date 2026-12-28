package auth

import (
	"api/internal/httpx"
	"api/internal/logging"
	"api/internal/user"
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type IRepository interface {
	Search(ctx context.Context, params user.SearchParams) ([]user.User, error)
	GetByUsername(ctx context.Context, username string) (*user.User, error)
	GetByID(ctx context.Context, ID int64) (*user.User, error)
	// SaveRefreshToken(ctx context.Context, userId int64, token string, expiresAt time.Time)
	Add(ctx context.Context, data user.CreateUser) (int64, error)
	Delete(ctx context.Context, ID int64) error
}

type IPasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(candidate, hashed string) (bool, error)
}

type Service struct {
	userRepo     IRepository
	tokenService httpx.TokenService
	hasher       IPasswordHasher
}

func NewService(
	repo IRepository,
	tokenService httpx.TokenService,
	hasher IPasswordHasher) *Service {
	return &Service{userRepo: repo, tokenService: tokenService, hasher: hasher}
}

func (s *Service) Login(ctx context.Context, request LoginRequest) (_ string, resultErr error) {
	defer logging.Track(ctx, "auth.service", "login", loginFailure)(&resultErr)

	user, err := s.userRepo.GetByUsername(ctx, request.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if !user.Active {
		return "", ErrInvalidCredentials
	}

	same, err := s.hasher.Compare(request.Password, user.PasswordHash)
	if err != nil {
		logging.Event(ctx, slog.LevelError, "auth.password", "verify", "failed", slog.String("error_code", "password_verification_failed"))
		return "", ErrInvalidCredentials
	}
	if !same {
		logging.Event(ctx, slog.LevelInfo, "auth.password", "verify", "rejected")
		return "", ErrInvalidCredentials
	}
	logging.Event(ctx, slog.LevelInfo, "auth.password", "verify", "ok")

	token, err := s.tokenService.IssueAccessToken(ctx, httpx.SessionIdentity{
		UserID:   user.ID,
		PersonID: user.PersonID,
	})
	if err != nil {
		logging.Event(ctx, slog.LevelError, "auth.token", "issue", "failed", slog.String("error_code", "access_token_issuance_failed"))
		return "", err
	}
	logging.Event(ctx, slog.LevelInfo, "auth.token", "issue", "ok")
	return token, nil
}

func loginFailure(err error) (slog.Level, string) {
	if errors.Is(err, ErrInvalidCredentials) {
		return slog.LevelWarn, "invalid_credentials"
	}
	return logging.Failure(err)
}

func (s *Service) ChangePassword(ctx context.Context, request LoginRequest) error {
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, request ForgotPasswordRequest) error {
	return nil
}

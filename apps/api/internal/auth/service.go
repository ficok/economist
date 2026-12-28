package auth

import (
	"api/internal/httpx"
	"api/internal/user"
	"context"
	"errors"
	"fmt"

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

func (s *Service) Login(ctx context.Context, request LoginRequest) (string, error) {
	user, err := s.userRepo.GetByUsername(ctx, request.Username)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		fmt.Println(fmt.Errorf("error retrieving user for %s: %w", request.Username, err))
		return "", err
	}

	if !user.Active {
		return "", ErrInvalidCredentials
	}

	same, err := s.hasher.Compare(request.Password, user.PasswordHash)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if same {
		token, err := s.tokenService.IssueAccessToken(ctx, httpx.SessionIdentity{
			UserID:   user.ID,
			PersonID: user.PersonID,
		})
		if err != nil {
			fmt.Println(fmt.Errorf("error issuing access token: %w", err))
			return "", err
		}

		return token, nil
	} else {
		return "", ErrInvalidCredentials
	}
}

func (s *Service) ChangePassword(ctx context.Context, request LoginRequest) error {
	return nil
}

func (s *Service) ForgotPassword(ctx context.Context, request ForgotPasswordRequest) error {
	return nil
}

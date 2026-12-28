package user

import (
	"api/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type IRepository interface {
	Search(ctx context.Context, params SearchParams) ([]User, error)
	Add(ctx context.Context, data CreateUser) (int64, error)
	Delete(ctx context.Context, ID int64) error
}

type IPasswordHasher interface {
	Hash(plain string) (string, error)
}

type Service struct {
	repo   IRepository
	hasher IPasswordHasher
}

func NewService(repo IRepository, hasher IPasswordHasher) *Service {
	return &Service{repo: repo, hasher: hasher}
}

func (s *Service) Search(ctx context.Context, params SearchParams) (_ []User, resultErr error) {
	defer logging.Track(ctx, "user.service", "search", nil)(&resultErr)
	return s.repo.Search(ctx, params)
}

func (s *Service) Add(ctx context.Context, data CreateUser) (_ int64, resultErr error) {
	defer logging.Track(ctx, "user.service", "create", nil)(&resultErr)
	passwordHash, err := s.hasher.Hash(data.Password)
	if err != nil {
		logging.Event(ctx, slog.LevelError, "auth.password", "hash", "failed", slog.String("error_code", "password_hash_failed"))
		return 0, fmt.Errorf("hash password: %w", err)
	}
	logging.Event(ctx, slog.LevelInfo, "auth.password", "hash", "ok")
	data.Password = passwordHash
	return s.repo.Add(ctx, data)
}

func (s *Service) Delete(ctx context.Context, ID int64) (resultErr error) {
	defer logging.Track(ctx, "user.service", "delete", nil)(&resultErr)
	return s.repo.Delete(ctx, ID)
}

func (s *Service) ValidateCreateInput(ctx context.Context, data CreateUser) (resultErr error) {
	defer logging.Track(ctx, "user.service", "validate_create", logging.InvalidInput)(&resultErr)
	var messages []string
	if strings.TrimSpace(data.Username) == "" {
		messages = append(messages, "Username cannot be empty")
	} else if len(data.Username) > 60 {
		messages = append(messages, "Username cannot be longer than 60 characters")
	}
	if len(data.Password) < 8 {
		messages = append(messages, "Password must be at least 8 characters")
	} else if len(data.Password) > 30 {
		messages = append(messages, "Password cannot be longer than 30 characters")
	}
	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, "; "))
}
func (s *Service) ValidateSearchParams(ctx context.Context, data SearchParams) (resultErr error) {
	defer logging.Track(ctx, "user.service", "validate_search", logging.InvalidInput)(&resultErr)
	if data.Page < 0 {
		return errors.New("Page cannot be negative")
	}
	if data.PageSize < 0 {
		return errors.New("PageSize cannot be negative")
	}
	return nil
}

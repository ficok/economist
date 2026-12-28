package person

import (
	"api/internal/logging"
	"context"
	"errors"
	"strings"
)

type IRepository interface {
	Search(ctx context.Context, params SearchParams) ([]Person, error)
	Add(ctx context.Context, data Person) (int64, error)
	Delete(ctx context.Context, ID int64) error
}

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Search(ctx context.Context, params SearchParams) (_ []Person, resultErr error) {
	defer logging.Track(ctx, "person.service", "search", nil)(&resultErr)
	return s.repo.Search(ctx, params)
}

func (s *Service) Add(ctx context.Context, data Person) (_ int64, resultErr error) {
	defer logging.Track(ctx, "person.service", "create", nil)(&resultErr)
	return s.repo.Add(ctx, data)
}

func (s *Service) Delete(ctx context.Context, ID int64) (resultErr error) {
	defer logging.Track(ctx, "person.service", "delete", nil)(&resultErr)
	return s.repo.Delete(ctx, ID)
}

func (s *Service) ValidateCreateInput(ctx context.Context, data Person) (resultErr error) {
	defer logging.Track(ctx, "person.service", "validate_create", logging.InvalidInput)(&resultErr)
	var messages []string
	if data.Name == "" {
		messages = append(messages, "Name cannot be empty")
	} else if len(data.Name) > 30 {
		messages = append(messages, "Name cannot be longer than 30 characters")
	}

	if data.Surname == "" {
		messages = append(messages, "Surname cannot be empty")
	} else if len(data.Surname) > 30 {
		messages = append(messages, "Surname cannot be longer than 30 characters")
	}

	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, "; "))
}
func (s *Service) ValidateSearchParams(ctx context.Context, data SearchParams) (resultErr error) {
	defer logging.Track(ctx, "person.service", "validate_search", logging.InvalidInput)(&resultErr)
	if data.Page < 0 {
		return errors.New("Page cannot be negative")
	}
	if data.PageSize < 0 {
		return errors.New("PageSize cannot be negative")
	}
	return nil
}

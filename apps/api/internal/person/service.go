package person

import (
	"context"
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

func (s *Service) Search(ctx context.Context, params SearchParams) ([]Person, error) {
	persons, err := s.repo.Search(ctx, params)
	if err != nil {
		return nil, err
	}

	return persons, nil
}

func (s *Service) Add(ctx context.Context, data Person) (int64, error) {
	ID, err := s.repo.Add(ctx, data)
	if err != nil {
		return 0, err
	}

	return ID, nil
}

func (s *Service) Delete(ctx context.Context, ID int64) error {
	err := s.repo.Delete(ctx, ID)
	if err != nil {
		return err
	}

	return nil
}

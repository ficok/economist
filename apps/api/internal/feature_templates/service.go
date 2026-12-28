package feature

import (
	"context"
	// "errors"
)

type IRepository interface {
	Search(ctx context.Context, params SearchParams) ([]FEATURE, error)
	Add(ctx context.Context, data FEATURE) (int64, error)
	Delete(ctx context.Context, ID int64) error
}

type Service struct {
	repo IRepository
}

func NewService(repo IRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Search(ctx context.Context, params SearchParams) ([]FEATURE, error) {
	return s.repo.Search(ctx, params)
}

func (s *Service) Add(ctx context.Context, data FEATURE) (int64, error) {
	return s.repo.Add(ctx, data)
}

func (s *Service) Delete(ctx context.Context, ID int64) error {
	return s.repo.Delete(ctx, ID)
}

func (s *Service) ValidateCreateInput(data FEATURE) error {
	return nil
}
func (s *Service) ValidateSearchParams(data SearchParams) error {
	return nil
}

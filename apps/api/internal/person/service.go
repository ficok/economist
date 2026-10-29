package person

import (
	"context"
	"errors"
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
	return s.repo.Search(ctx, params)
}

func (s *Service) Add(ctx context.Context, data Person) (int64, error) {
	return s.repo.Add(ctx, data)
}

func (s *Service) Delete(ctx context.Context, ID int64) error {
	return s.repo.Delete(ctx, ID)
}

func (s *Service) ValidateCreateInput(data Person) error {
	var err error
	if data.Name == "" {
		err = errors.New("Name cannot be empty")
	} else if len(data.Name) > 30 {
		err = errors.New("Name cannot be longer than 30 characters")
	}

	if data.Surname == "" {
		err = errors.New("Surname cannot be empty\n" + err.Error())
	}
	if len(data.Surname) > 30 {
		err = errors.New("Surname cannot be longer than 30 characters\n" + err.Error())
	}

	return err
}
func (s *Service) ValidateSearchParams(data SearchParams) error {
	return nil
}

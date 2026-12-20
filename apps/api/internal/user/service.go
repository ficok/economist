package user

import (
	"context"
	"fmt"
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

func (s *Service) Search(ctx context.Context, params SearchParams) ([]User, error) {
	return s.repo.Search(ctx, params)
}

func (s *Service) Add(ctx context.Context, data CreateUser) (int64, error) {
	passwordHash, err := s.hasher.Hash(data.Password)
	if err != nil {
		fmt.Println("password hashing error")
	}
	data.Password = passwordHash
	return s.repo.Add(ctx, data)
}

func (s *Service) Delete(ctx context.Context, ID int64) error {
	return s.repo.Delete(ctx, ID)
}

func (s *Service) ValidateCreateInput(data CreateUser) error {
	return nil
}
func (s *Service) ValidateSearchParams(data SearchParams) error {
	return nil
}

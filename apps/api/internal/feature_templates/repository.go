package feature

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Search(
	ctx context.Context,
	params SearchParams,
) ([]FEATURE, error) {
	return nil, nil
}

func (r *Repository) Add(ctx context.Context, data FEATURE) (int64, error) {
	return 0, nil
}

func (r *Repository) Delete(ctx context.Context, ID int64) error {
	return nil
}

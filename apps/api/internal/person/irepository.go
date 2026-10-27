package person

import (
	"context"
)

type IRepository interface {
	Search(ctx context.Context, params SearchParams) ([]Person, error)
	Add(ctx context.Context, data Person) (int64, error)
	Delete(ctx context.Context, ID int64) (error)
}
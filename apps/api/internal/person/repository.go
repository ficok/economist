package person

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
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
) ([]Person, error) {
	query := sq.
		Select("id", "name", "surname", "created_at").
		From("persons").
		PlaceholderFormat(sq.Dollar)

	if params.Name != nil && *params.Name != "" {
		query = query.Where(sq.Expr("name ILIKE ?", "%"+*params.Name+"%"))
	}

	if params.Surname != nil && *params.Surname != "" {
		query = query.Where(sq.Expr("surname ILIKE ?", "%"+*params.Surname+"%"))
	}

	query = query.OrderBy("id asc")

	if params.PageSize > 0 {
		page := params.Page
		if page < 1 {
			page = 1
		}

		query = query.
			Limit(uint64(params.PageSize)).
			Offset(uint64((page - 1) * params.PageSize))
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build person search query: %w", err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("search persons: %w", err)
	}

	defer rows.Close()

	persons := make([]Person, 0)
	for rows.Next() {
		var p Person
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Surname,
			&p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}

		persons = append(persons, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons: %w", err)
	}

	return persons, nil
}

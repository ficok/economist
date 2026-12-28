package person

import (
	"api/internal/database"
	"api/internal/logging"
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
) (_ []Person, resultErr error) {
	defer logging.Track(ctx, "person.repository", "search", database.Failure)(&resultErr)
	query := sq.
		Select("id", "name", "surname", "email", "phone", "created_at").
		From("persons").
		Where(sq.Eq{"deleted": false}).
		PlaceholderFormat(sq.Dollar)

	if params.Name != nil && *params.Name != "" {
		query = query.Where(sq.Expr("name ILIKE ?", "%"+*params.Name+"%"))
	}
	if params.Surname != nil && *params.Surname != "" {
		query = query.Where(sq.Expr("surname ILIKE ?", "%"+*params.Surname+"%"))
	}
	if params.Email != nil && *params.Email != "" {
		query = query.Where(sq.Expr("email ILIKE ?", "%"+*params.Email+"%"))
	}
	if params.Phone != nil && *params.Phone != "" {
		query = query.Where(sq.Expr("phone ILIKE ?", "%"+*params.Phone+"%"))
	}
	if params.NoAssignedUser != nil {
		const hasUser = "exists (select 1 from users where users.person_id = persons.id)"
		if *params.NoAssignedUser {
			query = query.Where(sq.Expr("not " + hasUser))
		} else {
			query = query.Where(sq.Expr(hasUser))
		}
	}

	if params.Keyword != nil && *params.Keyword != "" {
		pattern := "%" + *params.Keyword + "%"
		match := sq.Or{
			sq.ILike{"name": pattern},
			sq.ILike{"surname": pattern},
			sq.ILike{"phone": pattern},
		}
		query = query.Where(match)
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
			&p.Email,
			&p.Phone,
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

func (r *Repository) Add(ctx context.Context, data Person) (_ int64, resultErr error) {
	defer logging.Track(ctx, "person.repository", "create", database.Failure)(&resultErr)
	query, args, err := sq.
		Insert("persons").
		Columns("name", "surname", "email", "phone").
		Values(data.Name, data.Surname, data.Email, data.Phone).
		Suffix("returning id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var id int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *Repository) Delete(ctx context.Context, ID int64) (resultErr error) {
	defer logging.Track(ctx, "person.repository", "delete", database.Failure)(&resultErr)
	query, args, err := sq.
		Update("persons").
		Set("deleted", sq.Expr("true")).
		Set("deleted_at", sq.Expr("now()")).
		Where(sq.Eq{"id": ID}).
		Where(sq.Eq{"deleted": false}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("person not found or already deleted")
	}

	return nil
}

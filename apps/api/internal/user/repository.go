package user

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
) (_ []User, resultErr error) {
	defer logging.Track(ctx, "user.repository", "search", database.Failure)(&resultErr)
	query := sq.
		Select("id", "person_id", "username", "active", "email", "phone", "created_at").
		From("users").
		Where(sq.Eq{"deleted": false}).
		PlaceholderFormat(sq.Dollar)

	if params.Active != nil {
		query = query.Where(sq.Eq{"active": *params.Active})
	}

	if params.Keyword != nil && *params.Keyword != "" {
		pattern := "%" + *params.Keyword + "%"
		match := sq.Or{
			sq.ILike{"username": pattern},
			sq.ILike{"email": pattern},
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
		return nil, fmt.Errorf("build user search query: %w", err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("search persons: %w", err)
	}

	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID,
			&u.PersonID,
			&u.Username,
			&u.Active,
			&u.Email,
			&u.Phone,
			&u.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons: %w", err)
	}

	return users, nil
}

func (r *Repository) Add(ctx context.Context, data CreateUser) (_ int64, resultErr error) {
	defer logging.Track(ctx, "user.repository", "create", database.Failure)(&resultErr)
	query, args, err := sq.
		Insert("users").
		Columns("username", "person_id", "email", "phone", "active", "password_hash").
		Values(data.Username, data.PersonID, data.Email, data.Phone, true, data.Password).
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
	defer logging.Track(ctx, "user.repository", "delete", database.Failure)(&resultErr)
	query, args, err := sq.
		Update("users").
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
		return fmt.Errorf("user not found or already deleted")
	}

	return nil
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (_ *User, resultErr error) {
	defer logging.Track(ctx, "user.repository", "get_by_username", database.Failure)(&resultErr)
	query, args, err := sq.
		Select("id", "person_id", "username", "active", "email", "phone", "created_at", "password_hash").
		From("users").
		Where(sq.Eq{"username": username}).
		Where(sq.Eq{"deleted": false}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var u User
	err = r.pool.
		QueryRow(ctx, query, args...).
		Scan(
			&u.ID,
			&u.PersonID,
			&u.Username,
			&u.Active,
			&u.Email,
			&u.Phone,
			&u.CreatedAt,
			&u.PasswordHash)

	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *Repository) GetByID(ctx context.Context, ID int64) (_ *User, resultErr error) {
	defer logging.Track(ctx, "user.repository", "get_by_id", database.Failure)(&resultErr)
	query, args, err := sq.
		Select("id", "person_id", "username", "active", "email", "phone", "created_at", "password_hash").
		From("users").
		Where(sq.Eq{"id": ID}).
		Where(sq.Eq{"deleted": false}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var u User
	err = r.pool.
		QueryRow(ctx, query, args...).
		Scan(
			&u.ID,
			&u.PersonID,
			&u.Username,
			&u.Active,
			&u.Email,
			&u.Phone,
			&u.CreatedAt,
			&u.PasswordHash)

	if err != nil {
		return nil, err
	}

	return &u, nil
}

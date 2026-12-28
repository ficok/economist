package transaction

import (
	"api/internal/database"
	"api/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Search(ctx context.Context, userID int64, params SearchParams) (_ []Transaction, resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "search", database.Failure)(&resultErr)
	query := sq.
		Select("id", "type_id", "currency_id", "value::text", "date", "created_at").
		From("transactions").
		Where(sq.Eq{"user_id": userID}).
		Where("not deleted").
		OrderBy("date desc", "id desc").
		PlaceholderFormat(sq.Dollar)

	if params.TypeID != nil {
		query = query.Where(sq.Eq{"type_id": *params.TypeID})
	}
	if params.CurrencyID != nil {
		query = query.Where(sq.Eq{"currency_id": *params.CurrencyID})
	}
	if params.DateFrom != nil {
		query = query.Where("date >= ?::text::date", *params.DateFrom)
	}
	if params.DateTo != nil {
		query = query.Where("date <= ?::text::date", *params.DateTo)
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build transaction search query: %w", err)
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("search transactions: %w", err)
	}
	defer rows.Close()

	transactions := make([]Transaction, 0)
	for rows.Next() {
		var transaction Transaction
		var date time.Time
		if err := rows.Scan(&transaction.ID, &transaction.TypeID, &transaction.CurrencyID,
			&transaction.Value, &date, &transaction.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		transaction.Date = date.Format(time.DateOnly)
		transactions = append(transactions, transaction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate transactions: %w", err)
	}
	return transactions, nil
}

func (r *Repository) Add(ctx context.Context, userID int64, data CreateTransaction) (_ int64, resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "create", database.Failure)(&resultErr)
	const query = `insert into transactions (user_id, type_id, currency_id, value, date)
		values ($1, $2, $3, $4::text::numeric, $5::text::date)
		returning id`
	var id int64
	if err := r.pool.QueryRow(ctx, query, userID, data.TypeID, data.CurrencyID, data.Value, data.Date).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert transaction: %w", err)
	}
	return id, nil
}

func (r *Repository) Delete(ctx context.Context, userID, id int64) (resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "delete", deleteDatabaseFailure)(&resultErr)
	const query = `update transactions
		set deleted = true, deleted_at = now()
		where id = $1 and user_id = $2 and not deleted`
	tag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("soft-delete transaction: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func deleteDatabaseFailure(err error) (slog.Level, string) {
	if errors.Is(err, errNotFound) {
		return slog.LevelInfo, "not_found"
	}
	return database.Failure(err)
}

func (r *Repository) Balances(ctx context.Context, userID int64, asOf string) (_ CurrencyBalances, err error) {
	defer logging.Track(ctx, "transaction.repository", "balance", database.Failure)(&err)

	const query = `
		select coalesce(sum(amount) filter (where currency_id = $4), 0)::text,
		       coalesce(sum(amount) filter (where currency_id = $5), 0)::text,
		       coalesce(sum(amount) filter (where currency_id = $6), 0)::text
		from (
			select currency_id, case when type_id = $3 then value else -value end as amount
			from transactions
			where user_id = $1 and not deleted and date <= $2::text::date
		) as signed_transactions`
	var balances CurrencyBalances
	err = r.pool.QueryRow(ctx, query, userID, asOf, Income, RSD, EUR, USD).
		Scan(&balances.RSD, &balances.EUR, &balances.USD)
	return balances, err
}

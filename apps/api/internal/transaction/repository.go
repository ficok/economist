package transaction

import (
	"api/internal/database"
	"api/internal/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Categories(ctx context.Context, userID int64) (_ []string, resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "categories", database.Failure)(&resultErr)
	const query = `select name from categories where user_id = $1 order by lower(name)`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (r *Repository) Search(ctx context.Context, userID int64, params SearchParams) (_ []Transaction, resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "search", database.Failure)(&resultErr)
	query := sq.
		Select("transactions.id", "type_id", "currency_id", "value::text", "date", "transactions.created_at", `array(
			select categories.name
			from transaction_categories
			join categories on categories.id = transaction_categories.category_id
			where transaction_categories.transaction_id = transactions.id
			order by lower(categories.name)
		)`, `(
			select coalesce(sources.name, persons.name || ' ' || persons.surname)
			from transaction_sources
			join sources on sources.id = transaction_sources.source_id
			left join persons on persons.id = sources.person_id
			where transaction_sources.transaction_id = transactions.id
		)`, "debts.person_id", "debt_person.name || ' ' || debt_person.surname").
		From("transactions").
		LeftJoin("debts on debts.transaction_id = transactions.id").
		LeftJoin("persons as debt_person on debt_person.id = debts.person_id").
		Where(sq.Eq{"user_id": userID}).
		Where("not transactions.deleted").
		OrderBy("date desc", "transactions.id desc").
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
			&transaction.Value, &date, &transaction.CreatedAt, &transaction.Categories, &transaction.SourceName,
			&transaction.DebtPersonID, &transaction.DebtPersonName); err != nil {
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
	args := []any{userID, data.TypeID, data.CurrencyID, data.Value, data.Date}
	if len(data.CategoryNames) == 0 && data.Source == nil && data.DebtPersonID == nil {
		if err := r.pool.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			return 0, fmt.Errorf("insert transaction: %w", err)
		}
		return id, nil
	}

	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, query, args...).Scan(&id); err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}
		if len(data.CategoryNames) > 0 {
			if err := attachCategories(ctx, tx, userID, id, data.TypeID, data.CategoryNames); err != nil {
				return err
			}
		}
		if data.Source != nil {
			if err := attachSource(ctx, tx, userID, id, data.TypeID, *data.Source); err != nil {
				return err
			}
		}
		if data.DebtPersonID != nil {
			return attachDebt(ctx, tx, id, *data.DebtPersonID)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func attachDebt(ctx context.Context, tx pgx.Tx, transactionID, personID int64) error {
	// Keep the person active through commit, matching the check for person sources.
	const query = `insert into debts (transaction_id, person_id)
		select $1, id from persons where id = $2 and not deleted for share`
	tag, err := tx.Exec(ctx, query, transactionID, personID)
	if err != nil {
		return fmt.Errorf("attach debt: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errDebtPersonUnavailable
	}
	return nil
}

func attachCategories(ctx context.Context, tx pgx.Tx, userID, transactionID int64, typeID TypeID, categoryNames []string) error {
	names := make([]string, len(categoryNames))
	for i, name := range categoryNames {
		names[i] = strings.TrimSpace(name)
	}
	const createCategories = `insert into categories (user_id, name)
		select distinct on (lower(name)) $1::integer, name
		from unnest($2::text[]) with ordinality as input(name, position)
		order by lower(name), position
		on conflict (user_id, lower(name)) do nothing`
	if _, err := tx.Exec(ctx, createCategories, userID, names); err != nil {
		return fmt.Errorf("create categories: %w", err)
	}

	// A separate statement sees categories committed by concurrent inserts
	// that the previous statement skipped on a uniqueness conflict.
	const linkCategories = `insert into transaction_categories (transaction_id, category_id, user_id, type_id)
		select $1, id, user_id, $2 from categories
		where user_id = $3
			and lower(name) in (select lower(name) from unnest($4::text[]) as input(name))`
	if _, err := tx.Exec(ctx, linkCategories, transactionID, typeID, userID, names); err != nil {
		return fmt.Errorf("attach categories: %w", err)
	}
	return nil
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

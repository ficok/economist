package transaction

import (
	"api/internal/database"
	"api/internal/logging"
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) Sources(ctx context.Context, userID int64) (_ []Source, resultErr error) {
	defer logging.Track(ctx, "transaction.repository", "sources", database.Failure)(&resultErr)
	const query = `select coalesce(sources.name, persons.name || ' ' || persons.surname), sources.person_id
		from sources
		left join persons on persons.id = sources.person_id
		where sources.user_id = $1 and (sources.person_id is null or not persons.deleted)
		order by lower(coalesce(sources.name, persons.name || ' ' || persons.surname)), sources.id`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list sources: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Source])
}

func attachSource(ctx context.Context, tx pgx.Tx, userID, transactionID int64, typeID TypeID, source SourceSelection) error {
	var name *string
	if source.Name != nil {
		trimmed := strings.TrimSpace(*source.Name)
		name = &trimmed
		const createNamedSource = `insert into sources (user_id, name) values ($1, $2)
			on conflict (user_id, lower(name)) where name is not null do nothing`
		if _, err := tx.Exec(ctx, createNamedSource, userID, name); err != nil {
			return fmt.Errorf("create named source: %w", err)
		}
	} else {
		// Hold the person row through commit so soft deletion cannot race the attachment.
		const createPersonSource = `insert into sources (user_id, person_id)
			select $1, id from persons where id = $2 and not deleted for share
			on conflict (user_id, person_id) do nothing`
		if _, err := tx.Exec(ctx, createPersonSource, userID, source.PersonID); err != nil {
			return fmt.Errorf("create person source: %w", err)
		}
	}

	// Use a fresh statement snapshot to see a source inserted by a concurrent save.
	const linkSource = `insert into transaction_sources (transaction_id, source_id, user_id, type_id)
		select $1, sources.id, sources.user_id, $2 from sources
		left join persons on persons.id = sources.person_id
		where sources.user_id = $3 and (
			(sources.person_id = $4 and not persons.deleted)
			or (sources.name is not null and lower(sources.name) = lower($5::text))
		)`
	tag, err := tx.Exec(ctx, linkSource, transactionID, typeID, userID, source.PersonID, name)
	if err != nil {
		return fmt.Errorf("attach source: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errSourceUnavailable
	}
	return nil
}

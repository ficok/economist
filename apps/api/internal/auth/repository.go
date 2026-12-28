package auth

import (
	"context"
	"time"

	"api/internal/database"
	"api/internal/httpx"
	"api/internal/logging"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

func (r *SessionRepository) Create(ctx context.Context, identity httpx.SessionIdentity, digest, previousDigest []byte) (_ time.Time, err error) {
	defer logging.Track(ctx, "auth.repository", "create_session", database.Failure)(&err)

	const query = `
		with created as (
			insert into auth_sessions (id, credential_hash, user_id)
			select $1, $2, id from users where id = $3 and active and not deleted
			returning expires_at
		), replaced as (
			delete from auth_sessions
			where credential_hash = $4 and exists (select 1 from created)
		)
		select expires_at from created`
	var expiresAt time.Time
	err = r.pool.QueryRow(ctx, query, identity.SessionID, digest, identity.UserID, previousDigest).Scan(&expiresAt)
	return expiresAt, err
}

func (r *SessionRepository) Find(ctx context.Context, digest []byte, expectedSession string) (_ httpx.SessionIdentity, err error) {
	defer logging.Track(ctx, "auth.repository", "lookup_session", database.Failure)(&err)

	// Check the session and account together. Throttle activity updates to one
	// per minute while keeping lookup and any update in the same round trip.
	const query = `
		with valid as materialized (
			select s.id, s.user_id, u.person_id, s.last_seen_at
			from auth_sessions s
			join users u on u.id = s.user_id
			where s.credential_hash = $1
				and s.expires_at > now()
				and s.last_seen_at > now() - interval '7 days'
				and u.active and not u.deleted
		), activity as (
			update auth_sessions s set last_seen_at = now()
			from valid v
			where v.id = $2 and v.last_seen_at <= now() - interval '1 minute'
				and s.id = v.id and s.last_seen_at <= now() - interval '1 minute'
		)
		select id, user_id, person_id from valid`
	var identity httpx.SessionIdentity
	err = r.pool.QueryRow(ctx, query, digest, expectedSession).Scan(&identity.SessionID, &identity.UserID, &identity.PersonID)
	return identity, err
}

func (r *SessionRepository) Revoke(ctx context.Context, sessionID string) (err error) {
	defer logging.Track(ctx, "auth.repository", "revoke_session", database.Failure)(&err)
	_, err = r.pool.Exec(ctx, "delete from auth_sessions where id = $1", sessionID)
	return err
}

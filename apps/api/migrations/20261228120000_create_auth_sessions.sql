-- +goose Up
create table auth_sessions (
    id text primary key,
    credential_hash bytea not null unique,
    user_id integer not null references users (id) on delete cascade,
    created_at timestamptz not null default now(),
    last_seen_at timestamptz not null default now(),
    expires_at timestamptz not null default now() + interval '30 days',
    check (length(credential_hash) = 32)
);

create index auth_sessions_user_idx on auth_sessions (user_id);

-- +goose Down
drop table auth_sessions;

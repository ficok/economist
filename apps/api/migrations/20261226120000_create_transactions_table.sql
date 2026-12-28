-- +goose Up
create table transactions (
    id integer generated always as identity primary key,
    type_id smallint not null check (type_id in (1, 2)),
    currency_id smallint not null check (currency_id between 1 and 999),
    value numeric(19, 4) not null check (value > 0 and value <> 'NaN'::numeric),
    date date not null,
    created_at timestamptz not null default now(),
    deleted boolean not null default false,
    deleted_at timestamptz,

    constraint transactions_deletion_status_check check (deleted = (deleted_at is not null))
);

-- +goose Down
drop table transactions;

-- +goose Up
create table persons (
    id integer generated always as identity,
    name varchar(30) not null,
    surname varchar(30) not null,
    deleted boolean not null default false,
    created_at timestamp not null default now(),
    deleted_at timestamp null,

    constraint cst_if_deleted_deleted_at_nonnull check (deleted = false or deleted_at is not null)
);

-- +goose Down
drop table persons;

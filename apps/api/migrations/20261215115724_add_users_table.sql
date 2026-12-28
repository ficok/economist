-- +goose Up
create table users (
    id integer generated always as identity primary key,
    person_id integer not null,
    username varchar(60) not null,
    active boolean not null default false,
    email varchar(254) default null,
    phone varchar(20) default null,
    deleted boolean not null default false,
    created_at timestamp not null default now(),
    deleted_at timestamp default null,
    
    foreign key (person_id) references persons (id),
    constraint cst_if_deleted_deleted_at_nonnull check (deleted = false or deleted_at is not null)
);

-- +goose Down
drop table users;

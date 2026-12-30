-- +goose Up
create table sources (
    id integer generated always as identity primary key,
    user_id integer not null references users (id),
    name text check (name = btrim(name) and char_length(name) between 1 and 80),
    person_id integer references persons (id),
    check ((name is null) <> (person_id is null)),
    unique (id, user_id),
    unique (user_id, person_id)
);

create unique index sources_user_lower_name_idx on sources (user_id, lower(name)) where name is not null;

create table transaction_sources (
    transaction_id integer primary key,
    source_id integer not null,
    user_id integer not null,
    type_id smallint not null default 1 check (type_id = 1),
    foreign key (transaction_id, user_id, type_id)
        references transactions (id, user_id, type_id) on delete cascade,
    foreign key (source_id, user_id) references sources (id, user_id)
);

-- +goose Down
drop table transaction_sources;
drop table sources;

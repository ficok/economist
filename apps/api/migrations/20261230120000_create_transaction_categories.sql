-- +goose Up
create table categories (
    id integer generated always as identity primary key,
    user_id integer not null references users (id),
    name text not null check (name = btrim(name) and char_length(name) between 1 and 80),
    unique (id, user_id)
);

create unique index categories_user_lower_name_idx on categories (user_id, lower(name));

alter table transactions
    add constraint transactions_id_user_type_key unique (id, user_id, type_id);

create table transaction_categories (
    transaction_id integer not null,
    category_id integer not null,
    user_id integer not null,
    type_id smallint not null default 2 check (type_id = 2),
    primary key (transaction_id, category_id),
    foreign key (transaction_id, user_id, type_id)
        references transactions (id, user_id, type_id) on delete cascade,
    foreign key (category_id, user_id) references categories (id, user_id)
);

-- +goose Down
drop table transaction_categories;

alter table transactions drop constraint transactions_id_user_type_key;

drop table categories;

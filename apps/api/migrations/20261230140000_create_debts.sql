-- +goose Up
create table debts (
    transaction_id integer primary key references transactions (id) on delete cascade,
    person_id integer not null references persons (id)
);

create index debts_person_id_idx on debts (person_id);

-- +goose Down
drop table debts;

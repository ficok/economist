-- +goose Up
alter table transactions add column user_id integer not null references users (id);

create index transactions_user_date_idx on transactions (user_id, date desc, id desc);

-- +goose Down
drop index transactions_user_date_idx;

alter table transactions drop column user_id;

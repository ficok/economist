-- +goose Up
alter table persons add primary key (id);

-- +goose Down
alter table persons drop constraint persons_pkey;

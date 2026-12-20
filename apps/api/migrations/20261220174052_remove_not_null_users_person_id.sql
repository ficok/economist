-- +goose Up
alter table users alter column person_id drop not null;

-- +goose Down
alter table users alter column person_id set not null;

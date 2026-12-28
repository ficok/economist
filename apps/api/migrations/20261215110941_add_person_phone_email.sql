-- +goose Up
alter table persons add column email varchar(254);
alter table persons add column phone varchar(20);

-- +goose Down
alter table persons drop column email;
alter table persons drop drop column phone;
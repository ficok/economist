-- +goose Up
create unique index users_username_uidx on users (lower(username));

-- +goose Down
drop index users_username_uidx;

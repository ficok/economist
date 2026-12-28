-- This account is for the localhost-only demo. The password is economist-demo.
insert into users (username, password_hash, active)
values ('demo', '$argon2id$v=19$m=19456,t=2,p=1$ZWNvbm9taXN0LWRlbW8tdjE$aSQQzcGL/UXYevAwvyDlD8jdQW6xdtrCR4i1cdA9aG0', true)
on conflict (lower(username)) do nothing;

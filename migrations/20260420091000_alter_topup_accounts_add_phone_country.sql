-- +goose Up
alter table topup_accounts
    add column if not exists phone_number varchar(20) not null default '62',
    add column if not exists country_code varchar(10) not null default '62';

-- +goose Down
alter table topup_accounts
    drop column if exists country_code,
    drop column if exists phone_number;

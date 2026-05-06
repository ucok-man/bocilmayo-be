-- +goose Up
alter table games
    add column if not exists "cross_target_fields" json not null default '[]';

-- +goose Down
alter table games
    drop column if exists "cross_target_fields";

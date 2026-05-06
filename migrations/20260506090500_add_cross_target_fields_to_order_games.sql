-- +goose Up
alter table order_games
    add column if not exists "cross_target_fields" json not null default '[]';

-- +goose Down
alter table order_games
    drop column if exists "cross_target_fields";

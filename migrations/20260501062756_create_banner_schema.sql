-- +goose Up
create table if not exists banners (
    "id" serial primary key,
    "created_at" timestamp with time zone default current_timestamp,
    "updated_at" timestamp with time zone default current_timestamp,
    "is_active" boolean not null default true,

    "title" varchar(255) not null,
    "image_url" varchar(255) not null
);

-- +goose Down
drop table if exists banners;

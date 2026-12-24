create table if not exists urls (
    id varchar primary key,
    url varchar(1000) not null,
    hash varchar(16) not null unique,
    created_at integer not null default (unixepoch()),
    updated_at integer not null default(unixepoch())
);
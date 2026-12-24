-- name: ListUrls :many
select * from urls
where id = ?;

-- name: CreateUrl :one
insert into urls (id, url, hash) values (?, ?, ?) returning *;

-- name: GetUrl :one
select * from urls 
where url = ?;

-- name: GetUrlByhash :one
select * from urls
where hash = ?;
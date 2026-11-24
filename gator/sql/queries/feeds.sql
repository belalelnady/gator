-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetFeeds :many
SELECT 
    f.id,
    f.name as feed_name,
    f.url,
    f.user_id,
    u.name as user_name
FROM feeds as f 
INNER JOIN users as u
    ON f.user_id = u.id;


-- name: GetFeedByURL :one
SELECT *
FROM feeds 
WHERE url = $1;
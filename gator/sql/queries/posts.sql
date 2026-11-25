-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, published_at, title, url, description, feed_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetPostsForUser :many
SELECT
    p.id,
    p.title,
    p.description,
    p.url,
    p.published_at,
    p.created_at,
    f.name AS feed_name,
    f.id AS feed_id
FROM posts AS p
INNER JOIN feeds AS f
    ON p.feed_id = f.id
INNER JOIN feed_follows AS ff
    ON f.id = ff.feed_id
WHERE ff.user_id = $1
ORDER BY p.published_at DESC 
LIMIT $2;


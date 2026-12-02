-- name: GetPostsForUser :many
SELECT posts.*, feeds.name AS feed_name
FROM posts
    INNER JOIN feed_follows ON feed_follows.feed_id = posts.feed_id
    JOIN feeds ON feeds.id = posts.feed_id
WHERE feed_follows.user_id = $1
ORDER BY posts.created_at DESC
LIMIT $2;


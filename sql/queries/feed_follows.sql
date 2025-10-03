-- name: CreateFeedFollow :many
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (user_id, feed_id)
    VALUES ($1, $2)
    RETURNING *
)
SELECT iff.*, feeds.name AS feed_name, users.name AS username
FROM inserted_feed_follow AS iff
INNER JOIN users ON users.id = iff.user_id 
INNER JOIN feeds ON feeds.id = iff.feed_id;

-- name: GetFeedFollowsForUser :many
SELECT feeds.name AS feed_name, users.name AS username
FROM feed_follows
INNER JOIN feeds ON feeds.id = feed_follows.feed_id
INNER JOIN users ON users.id = feed_follows.user_id
WHERE feed_follows.user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2;
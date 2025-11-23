-- name: CreateShortUrl :one
INSERT INTO short_urls (
    short_code,
    long_url,
    expires_at
) VALUES (
    $1, $2, $3
)
RETURNING *;


-- name: GetUrlByCode :one
SELECT * FROM short_urls
WHERE short_code = $1 LIMIT 1;

-- name: DeleteUrl :exec
DELETE FROM short_urls
WHERE short_code = $1;

-- name: IncrementClickCount :exec
UPDATE short_urls
SET click_count = click_count + 1
WHERE short_code = $1;


-- name: ListUrls :many
SELECT * FROM short_urls
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: GetNextUrlId :one
SELECT nextval('short_urls_id_seq');
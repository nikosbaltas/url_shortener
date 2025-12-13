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

-- name: GetUrlById :one
SELECT * FROM short_urls
WHERE id = $1 LIMIT 1;

-- name: DeleteUrl :exec
DELETE FROM short_urls
WHERE short_code = $1;

-- name: IncrementClickCount :exec
UPDATE short_urls
SET click_count = click_count + 1
WHERE short_code = $1;

-- name: BatchIncrementClickCounts :exec
UPDATE short_urls
SET click_count = click_count + data.count
FROM (SELECT unnest($1::text[]) AS short_code, unnest($2::bigint[]) AS count) AS data
WHERE short_urls.short_code = data.short_code;


-- name: ListUrls :many
SELECT * FROM short_urls
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;


-- name: UpdateUrl :exec
UPDATE short_urls
SET
    short_code = COALESCE(sqlc.narg('short_code'), short_code),
    long_url = COALESCE(sqlc.narg('long_url'), long_url),
    expires_at = COALESCE(sqlc.narg('expires_at'), expires_at)
WHERE id = $1;
-- name: ListPublished :many
SELECT id, title, summary, external_url FROM projects
WHERE status = 'published' ORDER BY id DESC LIMIT 100;

-- name: ListPublished :many
SELECT id, title, summary, external_url FROM posts
WHERE status = 'published' ORDER BY id DESC LIMIT 100;

-- name: ListPublishedByTag :many
SELECT p.id,p.title,p.summary,p.external_url FROM posts p JOIN post_tags t ON t.post_id=p.id WHERE p.status='published' AND t.tag=? ORDER BY p.id DESC LIMIT 100;

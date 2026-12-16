-- +goose Up
CREATE TABLE post_categories (
 id INTEGER PRIMARY KEY,
 slug TEXT NOT NULL UNIQUE,
 name TEXT NOT NULL
);
INSERT INTO post_categories(slug,name) VALUES ('backend','بک‌اند'),('frontend','فرانت‌اند'),('devops','دواپس'),('embedded','امبدد و اینترنت اشیا'),('career','مسیر شغلی');
ALTER TABLE posts ADD COLUMN category_id INTEGER REFERENCES post_categories(id) ON DELETE SET NULL;
ALTER TABLE posts ADD COLUMN is_draft INTEGER NOT NULL DEFAULT 0 CHECK(is_draft IN (0,1));
CREATE TABLE post_schedules (
 post_id INTEGER PRIMARY KEY REFERENCES posts(id) ON DELETE CASCADE,
 publish_at INTEGER NOT NULL,
 actor_id INTEGER REFERENCES users(id) ON DELETE SET NULL
);
-- +goose Down
DROP TABLE post_schedules;
ALTER TABLE posts DROP COLUMN is_draft;
ALTER TABLE posts DROP COLUMN category_id;
DROP TABLE post_categories;

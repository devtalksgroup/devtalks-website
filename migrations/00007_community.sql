-- +goose Up
CREATE TABLE notifications (
 id INTEGER PRIMARY KEY,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 body TEXT NOT NULL DEFAULT '',
 link TEXT NOT NULL DEFAULT '',
 read_at INTEGER,
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX notifications_user ON notifications(user_id,id DESC);
CREATE TABLE post_tags (
 post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 tag TEXT NOT NULL,
 PRIMARY KEY(post_id,tag)
);
CREATE INDEX post_tags_name ON post_tags(tag,post_id);
CREATE TABLE post_comments (
 id INTEGER PRIMARY KEY,
 post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 body TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','published','rejected')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX post_comments_public ON post_comments(post_id,status,id);
CREATE TABLE post_reactions (
 post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 PRIMARY KEY(post_id,user_id)
);
CREATE TABLE post_bookmarks (
 post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 PRIMARY KEY(post_id,user_id)
);
-- +goose Down
DROP TABLE post_bookmarks;
DROP TABLE post_reactions;
DROP TABLE post_comments;
DROP TABLE post_tags;
DROP TABLE notifications;

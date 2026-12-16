-- +goose Up
CREATE TABLE projects (
 id INTEGER PRIMARY KEY,
 owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 summary TEXT NOT NULL,
 body TEXT NOT NULL,
 external_url TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','published','rejected')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch()),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX projects_status ON projects(status,id DESC);
CREATE INDEX projects_owner ON projects(owner_id,id DESC);
CREATE TABLE posts (
 id INTEGER PRIMARY KEY,
 owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 summary TEXT NOT NULL,
 body TEXT NOT NULL,
 external_url TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','published','rejected')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch()),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX posts_status ON posts(status,id DESC);
CREATE INDEX posts_owner ON posts(owner_id,id DESC);

-- +goose Down
DROP TABLE posts;
DROP TABLE projects;

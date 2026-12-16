-- +goose Up
ALTER TABLE projects ADD COLUMN lifecycle TEXT NOT NULL DEFAULT 'active' CHECK(lifecycle IN ('planning','active','completed','archived'));
ALTER TABLE projects ADD COLUMN license TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN demo_url TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN tech_stack TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN recruiting INTEGER NOT NULL DEFAULT 0 CHECK(recruiting IN (0,1));
CREATE TABLE project_members (
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role TEXT NOT NULL DEFAULT 'contributor',
 joined_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(project_id,user_id)
);
CREATE TABLE project_applications (
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 message TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','accepted','rejected','withdrawn')),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(project_id,user_id)
);
-- +goose Down
DROP TABLE project_applications;
DROP TABLE project_members;
ALTER TABLE projects DROP COLUMN recruiting;
ALTER TABLE projects DROP COLUMN tech_stack;
ALTER TABLE projects DROP COLUMN demo_url;
ALTER TABLE projects DROP COLUMN license;
ALTER TABLE projects DROP COLUMN lifecycle;

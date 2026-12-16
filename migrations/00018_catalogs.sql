-- +goose Up
ALTER TABLE events ADD COLUMN format TEXT NOT NULL DEFAULT 'in-person' CHECK(format IN ('in-person','online','hybrid'));
ALTER TABLE events ADD COLUMN online_url TEXT NOT NULL DEFAULT '';
ALTER TABLE events ADD COLUMN cover_id INTEGER REFERENCES media_assets(id) ON DELETE SET NULL;
ALTER TABLE projects ADD COLUMN category TEXT NOT NULL DEFAULT 'other' CHECK(category IN ('open-source','product','research','community','learning','other'));
ALTER TABLE projects ADD COLUMN cover_id INTEGER REFERENCES media_assets(id) ON DELETE SET NULL;
ALTER TABLE projects ADD COLUMN featured INTEGER NOT NULL DEFAULT 0 CHECK(featured IN (0,1));
CREATE INDEX projects_catalog ON projects(status,featured,category,id DESC);
-- +goose Down
DROP INDEX projects_catalog;
ALTER TABLE projects DROP COLUMN featured;
ALTER TABLE projects DROP COLUMN cover_id;
ALTER TABLE projects DROP COLUMN category;
ALTER TABLE events DROP COLUMN cover_id;
ALTER TABLE events DROP COLUMN online_url;
ALTER TABLE events DROP COLUMN format;

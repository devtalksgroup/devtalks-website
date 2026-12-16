-- +goose Up
ALTER TABLE member_profiles ADD COLUMN avatar TEXT NOT NULL DEFAULT '';
ALTER TABLE member_profiles ADD COLUMN linkedin_url TEXT NOT NULL DEFAULT '';
ALTER TABLE member_profiles ADD COLUMN experience TEXT NOT NULL DEFAULT '' CHECK(experience IN ('','junior','mid','senior','lead'));
ALTER TABLE member_profiles ADD COLUMN availability TEXT NOT NULL DEFAULT '' CHECK(availability IN ('','open','freelance','closed'));
ALTER TABLE member_profiles ADD COLUMN location TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX profile_avatar ON member_profiles(avatar) WHERE avatar!='';
CREATE TABLE project_github_metadata (
 project_id INTEGER PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
 source_url TEXT NOT NULL,
 full_name TEXT NOT NULL,
 stars INTEGER NOT NULL,
 forks INTEGER NOT NULL,
 language TEXT NOT NULL,
 license TEXT NOT NULL,
 fetched_at INTEGER NOT NULL
);
-- +goose Down
DROP TABLE project_github_metadata;
DROP INDEX profile_avatar;
ALTER TABLE member_profiles DROP COLUMN location;
ALTER TABLE member_profiles DROP COLUMN availability;
ALTER TABLE member_profiles DROP COLUMN experience;
ALTER TABLE member_profiles DROP COLUMN linkedin_url;
ALTER TABLE member_profiles DROP COLUMN avatar;

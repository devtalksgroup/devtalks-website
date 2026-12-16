-- +goose Up
ALTER TABLE member_profiles ADD COLUMN resume_url TEXT NOT NULL DEFAULT '';
-- +goose Down
ALTER TABLE member_profiles DROP COLUMN resume_url;

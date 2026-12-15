-- +goose Up
-- Accent of the DevTalks-style UI (only replaces the previous default).
UPDATE site_preferences SET accent = '#58a6ff' WHERE id = 1 AND accent = '#007f78';

-- +goose Down
UPDATE site_preferences SET accent = '#007f78' WHERE id = 1 AND accent = '#58a6ff';

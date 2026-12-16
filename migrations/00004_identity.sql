-- +goose Up
ALTER TABLE users ADD COLUMN phone TEXT;
CREATE UNIQUE INDEX users_phone ON users(phone);
CREATE TABLE otp_challenges (
 phone TEXT PRIMARY KEY,
 code_hash TEXT NOT NULL,
 expires_at INTEGER NOT NULL,
 attempts INTEGER NOT NULL DEFAULT 0,
 sent_at INTEGER NOT NULL
);
CREATE TABLE oauth_accounts (
 provider TEXT NOT NULL CHECK(provider='github'),
 provider_id TEXT NOT NULL,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 provider_login TEXT NOT NULL,
 PRIMARY KEY(provider,provider_id),
 UNIQUE(provider,user_id)
);
CREATE TABLE oauth_states (
 state_hash TEXT PRIMARY KEY,
 user_id INTEGER NOT NULL DEFAULT 0,
 expires_at INTEGER NOT NULL
);
-- +goose Down
DROP TABLE oauth_states;
DROP TABLE oauth_accounts;
DROP TABLE otp_challenges;
DROP INDEX users_phone;
ALTER TABLE users DROP COLUMN phone;

-- +goose Up
ALTER TABLE users ADD COLUMN mfa_secret TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN mfa_last_step INTEGER NOT NULL DEFAULT -1;
ALTER TABLE sessions ADD COLUMN mfa_verified INTEGER NOT NULL DEFAULT 0;
ALTER TABLE sessions ADD COLUMN issued_at INTEGER NOT NULL DEFAULT 0;
CREATE TABLE mfa_enrollments (
 user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 secret TEXT NOT NULL,
 session_hash TEXT NOT NULL,
 expires_at INTEGER NOT NULL
);
CREATE TABLE mfa_recovery_codes (
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 code_hash TEXT NOT NULL,
 PRIMARY KEY(user_id,code_hash)
);
CREATE TABLE account_challenges (
 purpose TEXT NOT NULL CHECK(purpose IN ('bind','reset')),
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 phone TEXT NOT NULL,
 code_hash TEXT NOT NULL,
 attempts INTEGER NOT NULL DEFAULT 0,
 expires_at INTEGER NOT NULL,
 sent_at INTEGER NOT NULL,
 PRIMARY KEY(purpose,user_id)
);
-- +goose Down
DROP TABLE account_challenges;
DROP TABLE mfa_recovery_codes;
DROP TABLE mfa_enrollments;
ALTER TABLE sessions DROP COLUMN issued_at;
ALTER TABLE sessions DROP COLUMN mfa_verified;
ALTER TABLE users DROP COLUMN mfa_last_step;
ALTER TABLE users DROP COLUMN mfa_secret;

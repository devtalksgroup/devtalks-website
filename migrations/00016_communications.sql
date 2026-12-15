-- +goose Up
ALTER TABLE users ADD COLUMN email TEXT;
CREATE UNIQUE INDEX users_email_unique ON users(email COLLATE NOCASE) WHERE email IS NOT NULL;
ALTER TABLE users ADD COLUMN newsletter_sms INTEGER NOT NULL DEFAULT 0 CHECK(newsletter_sms IN (0,1));
ALTER TABLE users ADD COLUMN newsletter_email INTEGER NOT NULL DEFAULT 0 CHECK(newsletter_email IN (0,1));
CREATE TABLE email_challenges (
 user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 email TEXT NOT NULL,
 code_hash TEXT NOT NULL,
 expires_at INTEGER NOT NULL,
 attempts INTEGER NOT NULL DEFAULT 0,
 sent_at INTEGER NOT NULL
);
CREATE TABLE smtp_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 username TEXT NOT NULL DEFAULT '',
 encrypted_password TEXT NOT NULL DEFAULT '',
 from_address TEXT NOT NULL,
 last_test_at INTEGER NOT NULL DEFAULT 0,
 last_test_status TEXT NOT NULL DEFAULT ''
);
CREATE TABLE campaigns (
 id INTEGER PRIMARY KEY,
 actor_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 channel TEXT NOT NULL CHECK(channel IN ('sms','email','inapp')),
 title TEXT NOT NULL,
 body TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'queued' CHECK(status IN ('queued','cancelled','finished')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE campaign_jobs (
 id INTEGER PRIMARY KEY,
 campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','processing','sent','failed','skipped')),
 attempts INTEGER NOT NULL DEFAULT 0,
 next_attempt INTEGER NOT NULL DEFAULT (unixepoch()),
 lease_until INTEGER NOT NULL DEFAULT 0,
 UNIQUE(campaign_id,user_id)
);
CREATE INDEX campaign_jobs_ready ON campaign_jobs(status,next_attempt,lease_until);
-- +goose Down
DROP TABLE campaign_jobs;
DROP TABLE campaigns;
DROP TABLE smtp_settings;
DROP TABLE email_challenges;
DROP INDEX users_email_unique;
ALTER TABLE users DROP COLUMN newsletter_email;
ALTER TABLE users DROP COLUMN newsletter_sms;
ALTER TABLE users DROP COLUMN email;

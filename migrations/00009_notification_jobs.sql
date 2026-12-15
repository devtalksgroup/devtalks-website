-- +goose Up
ALTER TABLE event_registrations ADD COLUMN sms_opt_in INTEGER NOT NULL DEFAULT 0 CHECK(sms_opt_in IN (0,1));
CREATE TABLE notification_jobs (
 id INTEGER PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 kind TEXT NOT NULL CHECK(kind='event-reminder'),
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','processing','sent','failed','skipped')),
 attempts INTEGER NOT NULL DEFAULT 0,
 next_attempt INTEGER NOT NULL DEFAULT (unixepoch()),
 lease_until INTEGER NOT NULL DEFAULT 0,
 last_error TEXT NOT NULL DEFAULT '',
 created_at INTEGER NOT NULL DEFAULT (unixepoch()),
 UNIQUE(event_id,user_id,kind)
);
CREATE INDEX notification_jobs_ready ON notification_jobs(status,next_attempt,lease_until);
-- +goose Down
DROP TABLE notification_jobs;
ALTER TABLE event_registrations DROP COLUMN sms_opt_in;

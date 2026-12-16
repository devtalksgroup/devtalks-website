-- +goose Up
CREATE TABLE events (
 id INTEGER PRIMARY KEY,
 title TEXT NOT NULL,
 summary TEXT NOT NULL,
 body TEXT NOT NULL,
 venue TEXT NOT NULL,
 starts_at INTEGER NOT NULL,
 ends_at INTEGER NOT NULL CHECK(ends_at>starts_at),
 registration_until INTEGER NOT NULL CHECK(registration_until<=starts_at),
 capacity INTEGER NOT NULL CHECK(capacity>0 AND capacity<=100000),
 status TEXT NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','published','completed','cancelled')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX events_status_start ON events(status,starts_at);
CREATE TABLE event_registrations (
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 status TEXT NOT NULL DEFAULT 'registered' CHECK(status IN ('registered','cancelled','attended')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch()),
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(event_id,user_id)
);
CREATE INDEX registrations_user ON event_registrations(user_id,event_id);
CREATE TABLE event_gallery (
 id INTEGER PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 filename TEXT NOT NULL UNIQUE,
 caption TEXT NOT NULL DEFAULT '',
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE sms_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 provider TEXT NOT NULL CHECK(provider='kavenegar'),
 encrypted_key TEXT NOT NULL,
 sender TEXT NOT NULL DEFAULT '',
 last_test_at INTEGER NOT NULL DEFAULT 0,
 last_test_status TEXT NOT NULL DEFAULT ''
);
-- +goose Down
DROP TABLE sms_settings;
DROP TABLE event_gallery;
DROP TABLE event_registrations;
DROP TABLE events;

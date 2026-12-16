-- +goose Up
CREATE TABLE event_speakers (
 id INTEGER PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 name TEXT NOT NULL,
 headline TEXT NOT NULL DEFAULT '',
 bio TEXT NOT NULL DEFAULT '',
 position INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE event_agenda (
 id INTEGER PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 description TEXT NOT NULL DEFAULT '',
 speaker_id INTEGER REFERENCES event_speakers(id) ON DELETE SET NULL,
 starts_at INTEGER NOT NULL,
 ends_at INTEGER NOT NULL CHECK(ends_at>starts_at)
);
CREATE TABLE event_resources (
 id INTEGER PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 title TEXT NOT NULL,
 url TEXT NOT NULL
);
CREATE TABLE event_tickets (
 event_id INTEGER NOT NULL,
 user_id INTEGER NOT NULL,
 token TEXT NOT NULL UNIQUE,
 PRIMARY KEY(event_id,user_id),
 FOREIGN KEY(event_id,user_id) REFERENCES event_registrations(event_id,user_id) ON DELETE CASCADE
);
CREATE TABLE event_certificates (
 id TEXT PRIMARY KEY,
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 recipient TEXT NOT NULL,
 event_title TEXT NOT NULL,
 issued_at INTEGER NOT NULL DEFAULT (unixepoch()),
 revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1)),
 UNIQUE(event_id,user_id)
);
CREATE TABLE event_feedback (
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 rating INTEGER NOT NULL CHECK(rating BETWEEN 1 AND 5),
 body TEXT NOT NULL DEFAULT '',
 updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(event_id,user_id)
);
-- +goose Down
DROP TABLE event_feedback;
DROP TABLE event_certificates;
DROP TABLE event_tickets;
DROP TABLE event_resources;
DROP TABLE event_agenda;
DROP TABLE event_speakers;

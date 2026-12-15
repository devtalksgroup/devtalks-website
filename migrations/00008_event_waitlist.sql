-- +goose Up
CREATE TABLE event_waitlist (
 event_id INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 created_at INTEGER NOT NULL DEFAULT (unixepoch()),
 PRIMARY KEY(event_id,user_id)
);
CREATE INDEX event_waitlist_order ON event_waitlist(event_id,created_at,user_id);
-- +goose Down
DROP TABLE event_waitlist;

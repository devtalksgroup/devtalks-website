-- +goose Up
ALTER TABLE sms_settings RENAME TO sms_settings_legacy;
CREATE TABLE sms_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 provider TEXT NOT NULL CHECK(provider IN ('kavenegar','smsir','ippanel','melipayamak')),
 encrypted_key TEXT NOT NULL,
 sender TEXT NOT NULL DEFAULT '',
 username TEXT NOT NULL DEFAULT '',
 last_test_at INTEGER NOT NULL DEFAULT 0,
 last_test_status TEXT NOT NULL DEFAULT ''
);
INSERT INTO sms_settings(id,provider,encrypted_key,sender,last_test_at,last_test_status)
 SELECT id,provider,encrypted_key,sender,last_test_at,last_test_status FROM sms_settings_legacy;
DROP TABLE sms_settings_legacy;
-- +goose Down
ALTER TABLE sms_settings RENAME TO sms_settings_multi;
CREATE TABLE sms_settings (
 id INTEGER PRIMARY KEY CHECK(id=1),
 provider TEXT NOT NULL CHECK(provider='kavenegar'),
 encrypted_key TEXT NOT NULL,
 sender TEXT NOT NULL DEFAULT '',
 last_test_at INTEGER NOT NULL DEFAULT 0,
 last_test_status TEXT NOT NULL DEFAULT ''
);
INSERT INTO sms_settings(id,provider,encrypted_key,sender,last_test_at,last_test_status)
 SELECT id,provider,encrypted_key,sender,last_test_at,last_test_status FROM sms_settings_multi WHERE provider='kavenegar';
DROP TABLE sms_settings_multi;

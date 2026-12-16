-- +goose Up
CREATE TABLE users (
 id INTEGER PRIMARY KEY,
 username TEXT NOT NULL COLLATE NOCASE UNIQUE,
 password_hash TEXT NOT NULL,
 role TEXT NOT NULL DEFAULT 'user' CHECK(role IN ('user','member','admin')),
 active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1)),
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE sessions (
 token_hash TEXT PRIMARY KEY,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at INTEGER NOT NULL
);
CREATE INDEX sessions_expiry ON sessions(expires_at);
CREATE TABLE login_attempts (
 subject TEXT PRIMARY KEY,
 attempts INTEGER NOT NULL,
 expires_at INTEGER NOT NULL
);
CREATE TABLE member_profiles (
 user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 display_name TEXT NOT NULL DEFAULT '',
 headline TEXT NOT NULL DEFAULT '',
 bio TEXT NOT NULL DEFAULT '',
 skills TEXT NOT NULL DEFAULT '',
 github_url TEXT NOT NULL DEFAULT '',
 website_url TEXT NOT NULL DEFAULT '',
 visible INTEGER NOT NULL DEFAULT 0 CHECK(visible IN (0,1))
);
CREATE TABLE pages (
 slug TEXT PRIMARY KEY,
 title TEXT NOT NULL,
 body TEXT NOT NULL,
 updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);
INSERT INTO pages(slug,title,body) VALUES
 ('about','درباره انجمن','انجمن برنامه‌نویسان کرمان بستری برای ارتباط، یادگیری و همکاری جامعه توسعه‌دهندگان است.'),
 ('rules','قوانین انجمن','به حقوق و حریم خصوصی اعضا احترام بگذارید و در گفتگوها حرفه‌ای رفتار کنید.'),
 ('membership','عضویت در انجمن','حساب کاربری بسازید، پروفایل خود را تکمیل کنید و برای تأیید عضویت منتظر بررسی مدیران باشید.');
CREATE TABLE contact_messages (
 id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 email TEXT NOT NULL,
 body TEXT NOT NULL,
 read_at INTEGER,
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE audit_logs (
 id INTEGER PRIMARY KEY,
 actor_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 action TEXT NOT NULL,
 target TEXT NOT NULL,
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX audit_recent ON audit_logs(created_at DESC);

-- +goose Down
DROP TABLE audit_logs;
DROP TABLE contact_messages;
DROP TABLE pages;
DROP TABLE member_profiles;
DROP TABLE login_attempts;
DROP TABLE sessions;
DROP TABLE users;

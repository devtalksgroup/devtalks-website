-- +goose Up
CREATE TABLE roles (
 id INTEGER PRIMARY KEY,
 slug TEXT NOT NULL UNIQUE,
 title TEXT NOT NULL,
 builtin INTEGER NOT NULL DEFAULT 0 CHECK(builtin IN (0,1))
);
CREATE TABLE role_permissions (
 role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
 permission TEXT NOT NULL CHECK(permission IN ('users.manage','pages.manage','projects.manage','posts.manage','events.manage','settings.manage','audit.read')),
 PRIMARY KEY(role_id,permission)
);
CREATE TABLE user_roles (
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
 PRIMARY KEY(user_id,role_id)
);
INSERT INTO roles(id,slug,title,builtin) VALUES
 (1,'moderator','ناظر محتوا',1),
 (2,'event-manager','مدیر رویداد',1),
 (3,'content-manager','مدیر محتوا',1),
 (4,'communications','مسئول ارتباطات',1),
 (5,'auditor','بازرس سیستم',1);
INSERT INTO role_permissions(role_id,permission) VALUES
 (1,'projects.manage'),(1,'posts.manage'),(2,'events.manage'),(3,'pages.manage'),(3,'posts.manage'),(4,'settings.manage'),(5,'audit.read');
-- +goose Down
DROP TABLE user_roles;
DROP TABLE role_permissions;
DROP TABLE roles;

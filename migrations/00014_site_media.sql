-- +goose Up
CREATE TABLE media_assets (
 id INTEGER PRIMARY KEY,
 owner_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 filename TEXT NOT NULL UNIQUE,
 original_name TEXT NOT NULL,
 mime TEXT NOT NULL CHECK(mime IN ('image/jpeg','application/pdf')),
 size INTEGER NOT NULL CHECK(size>=0),
 title TEXT NOT NULL,
 visibility TEXT NOT NULL DEFAULT 'private' CHECK(visibility IN ('private','public')),
 created_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE site_preferences (
 id INTEGER PRIMARY KEY CHECK(id=1),
 name TEXT NOT NULL,
 tagline TEXT NOT NULL,
 description TEXT NOT NULL,
 accent TEXT NOT NULL,
 logo_id INTEGER REFERENCES media_assets(id) ON DELETE SET NULL,
 hero_title TEXT NOT NULL,
 hero_body TEXT NOT NULL,
 contact_email TEXT NOT NULL DEFAULT ''
);
INSERT INTO site_preferences(id,name,tagline,description,accent,hero_title,hero_body) VALUES
 (1,'کرمان دولوپرز','با هم یاد می‌گیریم؛ با هم می‌سازیم.','انجمن برنامه‌نویسان کرمان؛ یادگیری، ارتباط و ساختن','#007f78','از کرمان، با هم می‌سازیم.','فضایی برای ارتباط برنامه‌نویسان، اشتراک دانش، پروژه‌های مشترک و رویدادهای تخصصی.');
CREATE TABLE site_menu_items (
 id INTEGER PRIMARY KEY,
 placement TEXT NOT NULL CHECK(placement IN ('header','footer')),
 label TEXT NOT NULL,
 url TEXT NOT NULL,
 position INTEGER NOT NULL DEFAULT 0,
 enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1))
);
INSERT INTO site_menu_items(placement,label,url,position) VALUES
 ('header','اعضا','/members',10),('header','پروژه‌ها','/projects',20),('header','مقالات','/blog',30),('header','رویدادها','/events',40),('header','درباره ما','/p/about',50),
 ('footer','قوانین','/p/rules',10),('footer','ارتباط با ما','/contact',20);
ALTER TABLE pages ADD COLUMN seo_title TEXT NOT NULL DEFAULT '';
ALTER TABLE pages ADD COLUMN seo_description TEXT NOT NULL DEFAULT '';
ALTER TABLE pages ADD COLUMN published INTEGER NOT NULL DEFAULT 1 CHECK(published IN (0,1));
INSERT INTO pages(slug,title,body) VALUES
 ('team','تیم اجرایی','اعضای تیم اجرایی انجمن در این صفحه معرفی می‌شوند.'),
 ('sponsors','حامیان','معرفی شرکت‌ها و حامیان انجمن.'),
 ('faq','سؤالات متداول','پرسش‌های متداول عضویت و رویدادهای انجمن.'),
 ('privacy','حریم خصوصی','اطلاعات عمومی پروفایل با انتخاب عضو منتشر می‌شود. برای درخواست حذف یا اصلاح اطلاعات از بخش ارتباط با ما استفاده کنید.');
-- +goose Down
DELETE FROM pages WHERE slug IN ('team','sponsors','faq','privacy');
ALTER TABLE pages DROP COLUMN published;
ALTER TABLE pages DROP COLUMN seo_description;
ALTER TABLE pages DROP COLUMN seo_title;
DROP TABLE site_menu_items;
DROP TABLE site_preferences;
DROP TABLE media_assets;

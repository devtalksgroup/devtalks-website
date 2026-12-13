#!/usr/bin/env python3
"""Generate public, SEO-friendly DevTalks content pages.

The website keeps its marketing pages separate from the app. Detail pages for
articles, events and member resumes are static HTML so they can be read and
indexed without signing in.
"""
from __future__ import annotations

import html
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SITE = "https://devtalks.ir"
BASE = "../"

LOGO = (
    '<span class="logo"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" '
    'stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'
    '<path d="m9 8-4 4 4 4"/><path d="M14.5 6 11 18"/><path d="m16 8 4 4-4 4"/></svg></span>'
)


def esc(value: str) -> str:
    return html.escape(value, quote=True)


def strip_tags(value: str) -> str:
    return re.sub(r"<[^>]+>", "", value).strip()


def header(active: str) -> str:
    items = [
        ("home", "خانه", "index.html"),
        ("events", "رویدادها", "events.html"),
        ("members", "اعضا", "members.html"),
        ("projects", "پروژه‌ها", "projects.html"),
        ("articles", "مقالات", "articles.html"),
    ]
    nav_parts = []
    for key, label, href in items:
        cls = ' class="active"' if key == active else ""
        nav_parts.append(f'<a href="{BASE}{href}"{cls}>{label}</a>')
    nav = "".join(nav_parts)
    return f'''
<header class="site-header" data-site-header>
  <div class="site-wrap nav-wrap">
    <a class="brand site-brand" href="{BASE}index.html" aria-label="DevTalks — خانه">
      {LOGO}
      <span class="brand-text"><span class="brand-name">Dev<span>Talks</span></span><span class="brand-sub">community // open source</span></span>
    </a>
    <nav class="site-nav" id="siteNav" aria-label="ناوبری اصلی">{nav}</nav>
    <div class="nav-actions">
      <button class="icon-btn" data-theme-toggle aria-label="تغییر تم" title="تغییر تم"></button>
      <a class="btn sm ghost" href="{BASE}login.html" data-auth="guest">ورود</a>
      <a class="btn sm primary" href="{BASE}signup.html" data-auth="guest">عضویت</a>
      <a class="nav-user" href="{BASE}app/index.html" data-auth="user" hidden>
        <span class="nav-avatar" data-user-initial>س</span>
        <span data-user-name>عضو DevTalks</span>
      </a>
      <button class="icon-btn" data-site-logout data-auth="user" hidden aria-label="خروج از حساب" title="خروج"><i data-icon="logout"></i></button>
      <button class="nav-burger" data-nav-toggle aria-label="باز کردن منو" aria-expanded="false" aria-controls="siteNav"><i data-icon="menu"></i></button>
    </div>
  </div>
</header>'''


def footer() -> str:
    return f'''
<footer class="site-footer">
  <div class="site-wrap">
    <div class="site-foot-grid">
      <div class="site-foot-brand">
        <a class="brand" href="{BASE}index.html" aria-label="DevTalks">
          {LOGO}
          <span class="brand-text"><span class="brand-name">Dev<span>Talks</span></span><span class="brand-sub">community // open source</span></span>
        </a>
        <p>جامعه‌ای باز از آدم‌های کنجکاو؛ برای یاد گرفتن، ساختن پروژه‌های مشترک و رشد کنار هم.</p>
        <div class="site-foot-socials">
          <a class="icon-btn" href="https://github.com" target="_blank" rel="noopener" aria-label="GitHub"><i data-icon="github" class="icon-sm"></i></a>
          <a class="icon-btn" href="mailto:hello@devtalks.ir" aria-label="ایمیل"><i data-icon="mail" class="icon-sm"></i></a>
          <a class="icon-btn" href="{BASE}signup.html" aria-label="عضویت"><i data-icon="send" class="icon-sm"></i></a>
        </div>
      </div>
      <div class="site-foot-col">
        <h4>community</h4>
        <a href="{BASE}events.html">رویدادها</a>
        <a href="{BASE}members.html">اعضا</a>
        <a href="{BASE}projects.html">پروژه‌ها</a>
        <a href="{BASE}articles.html">مقالات</a>
      </div>
      <div class="site-foot-col">
        <h4>get started</h4>
        <a href="{BASE}signup.html">ساخت حساب</a>
        <a href="{BASE}login.html">ورود به برنامه</a>
        <a href="{BASE}index.html#faq">سؤال‌های پرتکرار</a>
        <a href="{BASE}index.html#about">دربارهٔ DevTalks</a>
      </div>
      <div class="site-foot-news">
        <h4 style="font-family:var(--font-mono);font-size:9.5px;letter-spacing:.1em;text-transform:uppercase;color:var(--muted-2);margin-bottom:10px">newsletter</h4>
        <p>هر دو هفته یک ایمیل کوتاه: رویداد بعدی، پروژه‌های تازه و چند خواندنی خوب.</p>
        <form class="site-news-form" data-site-newsletter>
          <input class="input" type="email" placeholder="you@example.com" aria-label="ایمیل خبرنامه" required>
          <button class="btn primary" aria-label="عضویت در خبرنامه"><i data-icon="send" class="icon-sm"></i></button>
        </form>
      </div>
    </div>
    <div class="site-foot-bottom">
      <span>© ۱۴۰۵ DevTalks</span><span class="dot-sep">·</span>
      <span>ساخته‌شده با کنجکاوی، همکاری و کمی قهوه</span>
      <span class="mono">website v1.0</span>
    </div>
  </div>
</footer>'''


def page(title: str, description: str, canonical: str, active: str, content: str,
         jsonld: dict | None = None, og_type: str = "website", extra_head: str = "") -> str:
    ld = ""
    if jsonld:
        ld = '<script type="application/ld+json">' + json.dumps(jsonld, ensure_ascii=False) + "</script>"
    return f'''<!doctype html>
<html lang="fa" dir="rtl" data-theme="dark">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{esc(title)} — DevTalks</title>
  <meta name="description" content="{esc(description)}">
  <link rel="canonical" href="{canonical}">
  <meta property="og:type" content="{og_type}">
  <meta property="og:title" content="{esc(title)} — DevTalks">
  <meta property="og:description" content="{esc(description)}">
  <meta property="og:url" content="{canonical}">
  <meta property="og:site_name" content="DevTalks">
  <meta name="twitter:card" content="summary_large_image">
  <meta name="theme-color" content="#090d13">
  <script>try {{ var t = localStorage.getItem("dt-theme"); if (t) document.documentElement.setAttribute("data-theme", t); }} catch (e) {{}}</script>
  <link rel="icon" href="{BASE}assets/favicon.svg" type="image/svg+xml">
  <link rel="stylesheet" href="{BASE}assets/css/fonts.css">
  <link rel="stylesheet" href="{BASE}assets/css/style.css">
  <link rel="stylesheet" href="{BASE}assets/css/site.css">
  {extra_head}
  {ld}
</head>
<body class="site-body content-body" data-site-page="{active}">
<a class="skip-link" href="#main">پرش به محتوا</a>
{header(active)}
<main class="site-main content-main" id="main">
  <div class="site-wrap content-wrap">
    <div class="page">
{content}
    </div>
  </div>
</main>
{footer()}
<script src="{BASE}assets/js/icons.js"></script>
<script src="{BASE}assets/js/auth.js"></script>
<script src="{BASE}assets/js/site.js"></script>
</body>
</html>
'''


# ---------------------------------------------------------------------------
# Articles
# ---------------------------------------------------------------------------

ARTICLE_ORDER = ["start", "first-event", "open-source", "ask", "journey", "behind"]
ARTICLE_STYLE = {
    "start": ("#0c2d57", "#3a1d64", "؟", "هستی رضایی", "ه", "#2f81f7", "#a371f7", "نویسنده و راهنمای مسیر"),
    "first-event": ("#4a1d3f", "#7c2d12", "✦", "مهسا کریمی", "م", "#f778ba", "#d29922", "عضو جامعه و روایتگر"),
    "open-source": ("#0f3d3e", "#155e75", "{ }", "پویا نیک‌پور", "پ", "#14b8a6", "#84cc16", "مهندس زیرساخت"),
    "ask": ("#172554", "#581c87", "…", "حسین رضایی", "ح", "#14b8a6", "#84cc16", "معلم و تولیدکنندهٔ محتوا"),
    "journey": ("#1e1b4b", "#0e7490", "→", "رضا شریفی", "ر", "#8b5cf6", "#06b6d4", "توسعه‌دهندهٔ موبایل"),
    "behind": ("#3f1d38", "#9a3412", "◎", "مریم رستمی", "م", "#0e7490", "#3fb950", "مدیر جامعه"),
}


def article_sections(body: str) -> tuple[str, list[tuple[str, str]]]:
    toc: list[tuple[str, str]] = []
    counter = 0

    def repl(match: re.Match) -> str:
        nonlocal counter
        counter += 1
        title = strip_tags(match.group(1))
        toc.append((f"sec-{counter}", title))
        return f'<h2 id="sec-{counter}"><span class="h">##</span>{match.group(1)}</h2>'

    return re.sub(r"<h2>(.*?)</h2>", repl, body, flags=re.S), toc


def article_page(key: str, data: dict, index: int) -> str:
    slug = data["slug"]
    c1, c2, glyph, author, initial, a1, a2, author_role = ARTICLE_STYLE[key]
    body, toc = article_sections(data["body"])
    member = data.get("member", "")
    member_link = f"../members/{member}.html" if member else "../members.html"
    member_label = "دیدن رزومهٔ نویسنده" if member else "آشنایی با اعضای جامعه"
    prev_key = ARTICLE_ORDER[index - 1] if index > 0 else None
    next_key = ARTICLE_ORDER[index + 1] if index < len(ARTICLE_ORDER) - 1 else None
    prev = ALL_ARTICLES[prev_key] if prev_key else None
    nxt = ALL_ARTICLES[next_key] if next_key else None
    nav_left = (
        f'<a href="{prev["slug"]}.html"><span><i data-icon="arrow-right" class="icon-xs"></i> مقالهٔ قبلی</span><b>{esc(prev["title"])}</b></a>'
        if prev else '<span></span>'
    )
    nav_right = (
        f'<a href="{nxt["slug"]}.html" style="text-align:end"><span style="justify-content:flex-end">مقالهٔ بعدی <i data-icon="arrow-left" class="icon-xs"></i></span><b>{esc(nxt["title"])}</b></a>'
        if nxt else '<span></span>'
    )
    toc_html = "".join(f'<a href="#{anchor}">{esc(title)}</a>' for anchor, title in toc)
    tags = "".join(f'<span class="tag plain">{esc(tag)}</span>' for tag in data["tags"] if tag != data["tag"])
    description = data["description"]
    canonical = f"{SITE}/articles/{slug}.html"

    content = f'''
<div class="read-progress" id="readProgress"><i></i></div>
<div class="content-crumb">
  <a href="{BASE}articles.html"><i data-icon="arrow-right" class="icon-xs"></i> مقالات</a>
  <span class="sep">/</span><span class="current">{esc(data["tag"])}</span>
</div>

<article>
  <div class="article-hero">
    <div class="chips">
      <span class="tag {data["tagClass"]}">{esc(data["tag"])}</span>{tags}
    </div>
    <h1>{esc(data["title"])}</h1>
    <p class="lede">{data["lede"]}</p>
    <div class="article-byline">
      <div class="who">
        <span class="avatar" style="--a1:{a1};--a2:{a2}">{initial}</span>
        <div><b>{esc(author)}</b><span>{esc(author_role)} · عضو DevTalks</span></div>
      </div>
      <span class="meta-row" style="margin-inline-start:12px">
        <span class="item"><i data-icon="calendar" class="icon-xs"></i> {esc(data["date"])}</span>
        <span class="item"><i data-icon="clock" class="icon-xs"></i> {esc(data["read"])} مطالعه</span>
      </span>
      <span class="spacer"></span>
      <div class="chips">
        <button class="icon-btn" data-copy="{canonical}" aria-label="کپی لینک" title="کپی لینک"><i data-icon="link" class="icon-sm"></i></button>
        <button class="icon-btn" data-toast="لینک مقاله آمادهٔ اشتراک‌گذاری است" aria-label="اشتراک‌گذاری" title="اشتراک‌گذاری"><i data-icon="send" class="icon-sm"></i></button>
      </div>
    </div>
    <div class="article-cover" style="background:linear-gradient(125deg, {c1}, {c2} 62%, {c1})">
      <span class="quote-mark">“</span>
      <span class="glyph">{glyph}</span>
      <span class="tag">{esc(data["tag"]).upper()} · {esc(data["read"])}</span>
    </div>
  </div>

  <div class="article-layout">
    <article class="article-main prose">
      {body}
      <div class="public-gate" style="margin-top:28px">
        <span class="icon-tile"><i data-icon="message-square"></i></span>
        <div class="gate-copy"><b>نظرت را با جامعه به اشتراک بگذار</b><p>خواندن این مقاله برای همه آزاد است. برای ثبت نظر یا نوشتن مقاله، وارد برنامه شو.</p></div>
        <a class="btn primary" href="{BASE}login.html" data-auth-gate data-next="app/articles.html#comments">ثبت نظر در برنامه</a>
      </div>

      <div class="author-box">
        <span class="avatar lg" style="--a1:{a1};--a2:{a2}">{initial}</span>
        <div class="who"><b>{esc(author)}</b><span>{esc(author_role)} · عضو DevTalks</span></div>
        <p>نوشتن برای DevTalks یعنی تجربهٔ واقعی را به زبان ساده به اشتراک گذاشتن. اگر دربارهٔ این متن سؤالی داری، در برنامه یا رویداد بعدی پیدایمان کن.</p>
        <a class="btn sm" href="{member_link}"><i data-icon="user" class="icon-sm"></i> {member_label}</a>
      </div>

      <div class="article-nav">
        {nav_left}
        {nav_right}
      </div>
    </article>

    <aside class="toc">
      <div class="toc-title">ON THIS PAGE</div>
      <div class="toc-list">{toc_html}</div>
      <div class="toc-share">
        <button class="icon-btn" data-copy="{canonical}" aria-label="کپی لینک"><i data-icon="link" class="icon-sm"></i></button>
        <button class="icon-btn" data-toast="لینک مقاله آمادهٔ اشتراک‌گذاری است" aria-label="اشتراک‌گذاری"><i data-icon="send" class="icon-sm"></i></button>
        <a class="icon-btn" href="{BASE}articles.html" aria-label="همهٔ مقالات"><i data-icon="book-open" class="icon-sm"></i></a>
      </div>
      <div style="margin-top:16px;padding-top:14px;border-top:1px solid var(--border);font-size:9.5px;color:var(--muted);line-height:1.9">
        <b style="display:block;color:var(--text-2);margin-bottom:4px">در خبرنامه عضو شو</b>
        هر دو هفته یک ایمیل خواندنی.
        <form class="news-form" data-newsletter style="margin-top:8px">
          <input class="input" type="email" placeholder="email" aria-label="ایمیل" required style="height:30px;font-size:9.5px">
          <button class="btn primary sm" aria-label="ثبت"><i data-icon="send" class="icon-xs"></i></button>
        </form>
        <div class="resume-print-note">خواندن مقاله بدون عضویت آزاد است.</div>
      </div>
    </aside>
  </div>
</article>'''

    jsonld = {
        "@context": "https://schema.org",
        "@type": "Article",
        "headline": data["title"],
        "description": description,
        "author": {"@type": "Person", "name": author},
        "publisher": {"@type": "Organization", "name": "DevTalks"},
        "datePublished": "2026-11-01",
        "inLanguage": "fa-IR",
        "mainEntityOfPage": canonical,
        "url": canonical,
    }
    return page(data["title"], description, canonical, "articles", content, jsonld, "article")


# ---------------------------------------------------------------------------
# Events
# ---------------------------------------------------------------------------

EVENTS = [
    {
        "slug": "live-idea", "title": "شب گفت‌وگو: از ایده تا اولین قدم", "status": "live",
        "format": "online", "date": "۳ آذر ۱۴۰۵", "weekday": "سه‌شنبه", "time": "۱۸:۰۰ تا ۲۱:۳۰",
        "location": "پلتفرم اختصاصی DevTalks", "capacity": 180, "registered": 180,
        "iso": "2026-12-03T18:00:00+03:30", "end": "2026-12-03T21:30:00+03:30",
        "glyph": "◉", "c1": "#0c2d57", "c2": "#3a1d64",
        "description": "سه نفر از جامعه دربارهٔ ایده‌ای می‌گویند که آن را به قدم اول تبدیل کردند؛ از تردید و شروع‌های کوچک تا چیزی که امروز می‌سازند.",
        "lede": "سه نفر از جامعه دربارهٔ ایده‌ای می‌گویند که آن را به قدم اول تبدیل کردند؛ از تردید و شروع‌های کوچک تا چیزی که امروز به آن افتخار می‌کنند. جلسه با پرسش‌وپاسخ آزاد ادامه پیدا می‌کند.",
        "about": [
            "این جلسه برای کسانی است که ایده‌ای در ذهن دارند اما نمی‌دانند از کجا شروع کنند. سه مهمان از مسیرهای متفاوت می‌گویند: چه چیزی باعث شد شروع کنند، اولین قدمشان چه بود و چه چیزهایی را اشتباه فهمیده بودند.",
            "بخش دوم جلسه به پرسش‌وپاسخ آزاد اختصاص دارد. می‌توانی سؤالت را از قبل بفرستی یا همان‌جا مطرح کنی. جلسه ضبط می‌شود و برای اعضای جامعه در آرشیو می‌ماند.",
        ],
        "tags": ["شروع مسیر", "گفت‌وگو", "مناسب همه"],
        "speakers": [
            ("سارا احمدی", "طراح تجربهٔ کاربری", "س", "#2f81f7", "#a371f7", "طراحی"),
            ("رضا شریفی", "توسعه‌دهندهٔ موبایل", "ر", "#8b5cf6", "#06b6d4", "شروع کردن"),
            ("مریم رستمی", "مدیر جامعه", "م", "#0e7490", "#3fb950", "همراهی"),
        ],
        "agenda": [
            ("18:00", "خوش‌آمد و معرفی", "شروع دقیق؛ یک معرفی کوتاه از جامعه و مهمان‌ها."),
            ("18:15", "از ایده تا قدم اول", "سارا احمدی · چطور یک ایدهٔ مبهم را به یک کار کوچک و قابل شروع تبدیل کنیم."),
            ("18:50", "اولین تجربهٔ من", "رضا شریفی · از تماشا کردن تا اولین مشارکت واقعی."),
            ("19:25", "استراحت کوتاه", "۱۰ دقیقه فرصت برای نوشتن سؤال‌ها."),
            ("19:40", "پرسش‌وپاسخ آزاد", "مریم رستمی · گفت‌وگو با مهمان‌ها و حاضران."),
        ],
        "faq": [
            ("جلسه ضبط می‌شود؟", "بله. ویدیو حداکثر یک هفته بعد برای اعضای جامعه در آرشیو منتشر می‌شود."),
            ("برای شرکت باید عضو باشم؟", "برای ورود به جلسه و ثبت‌نام، باید عضو DevTalks باشی. مشاهدهٔ این صفحه برای همه آزاد است."),
            ("پیش‌نیاز فنی دارد؟", "نه. این جلسه برای همه طراحی شده و پر از اصطلاح تخصصی نیست."),
        ],
        "related": ["story-night", "autumn-meetup", "resume-workshop"],
    },
    {
        "slug": "story-night", "title": "شب قصه‌های فناوری", "status": "upcoming",
        "format": "online", "date": "۱۲ دی ۱۴۰۵", "weekday": "شنبه", "time": "۱۸:۰۰ تا ۲۰:۳۰",
        "location": "پلتفرم اختصاصی DevTalks", "capacity": 180, "registered": 138,
        "iso": "2027-01-02T18:00:00+03:30", "end": "2027-01-02T20:30:00+03:30",
        "glyph": "✦", "c1": "#4a1d3f", "c2": "#7c2d12",
        "description": "چهار روایت واقعی از شروع کردن؛ برای کسانی که دوست دارند بدانند آدم‌های دیگر چطور مسیرشان را پیدا کردند.",
        "lede": "چهار نفر از مسیرشان می‌گویند؛ از اولین قدم و شکست‌ها تا چیزی که امروز می‌سازند. یک شب ساده و صمیمی برای شنیدن قصه‌هایی که شاید شبیه قصهٔ خودت باشند.",
        "about": [
            "«شب قصه‌های فناوری» یک رویداد گفت‌وگومحور است؛ بدون اسلایدهای پیچیده و بدون اصطلاح‌های سنگین. مهمان‌ها از تجربهٔ خودشان می‌گویند و بعد از هر روایت، فرصت پرسش هست.",
            "اگر تازه شروع کرده‌ای یا هنوز مطمئن نیستی، این رویداد جای خوبی برای شروع است. لازم نیست چیزی ارائه بدهی؛ فقط بیا و گوش کن.",
        ],
        "tags": ["روایت", "مناسب همه", "آنلاین"],
        "speakers": [
            ("هستی رضایی", "نویسنده و راهنمای مسیر", "ه", "#2f81f7", "#a371f7", "شروع از صفر"),
            ("حسین رضایی", "معلم و تولیدکنندهٔ محتوا", "ح", "#14b8a6", "#84cc16", "یاد گرفتن"),
            ("زهرا کاظمی", "عکاس و روایتگر رویداد", "ز", "#f59e0b", "#ef4444", "روایت"),
        ],
        "agenda": [
            ("18:00", "خوش‌آمد", "یک شروع کوتاه و معرفی مهمان‌ها."),
            ("18:10", "قصهٔ اول: شروع از صفر", "هستی رضایی · چطور بدون پیش‌زمینهٔ فنی اولین قدم را برداشت."),
            ("18:40", "قصهٔ دوم: یاد گرفتن در جمع", "حسین رضایی · نقش جامعه و همراهی در مسیر یادگیری."),
            ("19:10", "استراحت", "چای و چند دقیقه گفت‌وگوی آزاد."),
            ("19:20", "قصهٔ سوم: ثبت لحظه‌ها", "زهرا کاظمی · روایت کردن جامعه از پشت دوربین."),
            ("19:50", "پرسش‌وپاسخ", "گفت‌وگوی آزاد با مهمان‌ها."),
        ],
        "faq": [
            ("رویداد برای تازه‌کارها مناسب است؟", "بله، این رویداد مخصوص کسانی است که تازه شروع کرده‌اند یا هنوز مرددند."),
            ("ثبت‌نام رایگان است؟", "بله، برای اعضای جامعه رایگان است."),
            ("لینک جلسه چه زمانی می‌آید؟", "حدود ۲۴ ساعت قبل از رویداد برای اعضای ثبت‌نام‌شده ایمیل می‌شود."),
        ],
        "related": ["autumn-meetup", "resume-workshop", "live-idea"],
    },
    {
        "slug": "autumn-meetup", "title": "دورهمی پاییزی DevTalks", "status": "upcoming",
        "format": "inperson", "date": "۲۵ آذر ۱۴۰۵", "weekday": "چهارشنبه", "time": "۱۶:۰۰ تا ۱۹:۰۰",
        "location": "کارگاه نوآوری · تهران", "capacity": 80, "registered": 64,
        "iso": "2026-12-16T16:00:00+03:30", "end": "2026-12-16T19:00:00+03:30",
        "glyph": "◎", "c1": "#172554", "c2": "#0e7490",
        "description": "یک عصر بدون سخنرانی رسمی؛ بازی، گفت‌وگو و آشنایی با آدم‌هایی که مثل تو کنجکاوند.",
        "lede": "یک عصر بدون سخنرانی رسمی؛ بازی، گفت‌وگو و آشنایی با آدم‌هایی که مثل تو کنجکاوند. با پذیرایی و فضای دوستانه.",
        "about": [
            "دورهمی پاییزی، ساده‌ترین و صمیمی‌ترین رویداد جامعه است. هیچ برنامهٔ رسمی و اسلایدی وجود ندارد؛ فقط چند بازی گروهی، گفت‌وگو و فرصت آشنا شدن.",
            "اگر از رویدادهای رسمی خسته شده‌ای یا فقط می‌خواهی چند آدم تازه ببینی، این دورهمی جای توست. تنها یا با دوستت بیا؛ هر دو خوب است.",
        ],
        "tags": ["دورهمی", "حضوری", "شبکه‌سازی"],
        "speakers": [
            ("مریم رستمی", "میزبان جامعه", "م", "#0e7490", "#3fb950", "میزبانی"),
            ("زهرا کاظمی", "عکاس رویداد", "ز", "#f59e0b", "#ef4444", "ثبت لحظه‌ها"),
        ],
        "agenda": [
            ("16:00", "خوش‌آمد و پذیرایی", "آشنایی اولیه و یک بازی کوتاه برای شکستن یخ."),
            ("16:40", "گفت‌وگوی آزاد", "چند میز موضوعی؛ هر کس سر میزی می‌نشیند که برایش جذاب‌تر است."),
            ("17:40", "بازی گروهی", "یک بازی سبک و بدون فشار، برای آشنایی بیشتر."),
            ("18:20", "دورهمی و عکس", "فرصت گفت‌وگوی آزاد و عکس یادگاری."),
        ],
        "faq": [
            ("باید عضو باشم؟", "برای ثبت‌نام بله. مشاهدهٔ این صفحه برای همه آزاد است."),
            ("می‌توانم دوستم را بیاورم؟", "بله، اما هر نفر باید جداگانه ثبت‌نام کند تا ظرفیت رعایت شود."),
            ("پارکینگ دارد؟", "جزئیات دسترسی بعد از ثبت‌نام برایت ارسال می‌شود."),
        ],
        "related": ["story-night", "community-picnic", "live-idea"],
    },
    {
        "slug": "resume-workshop", "title": "کارگاه رزومه و پروفایل حرفه‌ای", "status": "upcoming",
        "format": "online", "date": "۳ بهمن ۱۴۰۵", "weekday": "شنبه", "time": "۱۷:۰۰ تا ۱۹:۰۰",
        "location": "پلتفرم اختصاصی DevTalks", "capacity": 60, "registered": 41,
        "iso": "2027-01-23T17:00:00+03:30", "end": "2027-01-23T19:00:00+03:30",
        "glyph": "↗", "c1": "#0f3d3e", "c2": "#155e75",
        "description": "با هم رزومه‌ات را می‌نویسیم و دربارهٔ اینکه چطور مسیر شغلی‌ات را روایت کنی حرف می‌زنیم.",
        "lede": "با هم رزومه‌ات را می‌نویسیم و دربارهٔ اینکه چطور مسیر شغلی‌ات را روایت کنی حرف می‌زنیم. برای تازه‌کارها و کسانی که دنبال تغییر مسیرند.",
        "about": [
            "رزومه فقط فهرست مهارت‌ها نیست؛ روایت مسیر توست. در این کارگاه با تمرین‌های کوتاه، ساختار یک رزومهٔ روشن را می‌سازیم و یاد می‌گیریم چطور تجربه‌های کوچک را هم ارزشمند نشان دهیم.",
            "برای شرکت لازم نیست رزومهٔ آماده داشته باشی. اگر هم داری، می‌توانی در بخش بازخورد آن را بهتر کنی.",
        ],
        "tags": ["کارگاه", "مسیر شغلی", "رزومه"],
        "speakers": [
            ("الهام صادقی", "مدیر محصول", "ا", "#e85d4a", "#bc8cff", "روایت مسیر"),
            ("حسین رضایی", "معلم و تولیدکنندهٔ محتوا", "ح", "#14b8a6", "#84cc16", "نوشتن"),
        ],
        "agenda": [
            ("17:00", "شروع و معرفی", "هدف کارگاه و تمرین کوتاه اول."),
            ("17:15", "ساختار یک رزومهٔ روشن", "چه چیزهایی باید باشند و چه چیزهایی نه."),
            ("17:50", "تمرین: تجربه‌ات را روایت کن", "نوشتن یک بخش از رزومه با راهنمایی."),
            ("18:20", "بازخورد گروهی", "چند نمونه با هم بررسی می‌شوند."),
            ("18:45", "پرسش‌وپاسخ", "سؤال‌های آزاد دربارهٔ رزومه و مسیر شغلی."),
        ],
        "faq": [
            ("باید رزومهٔ آماده داشته باشم؟", "نه. با یک برگه و چند یادداشت از تجربه‌هایت بیا."),
            ("برای تازه‌کارها مناسب است؟", "بله، بخش زیادی از کارگاه برای کسانی است که تجربهٔ رسمی کمتری دارند."),
            ("جلسه ضبط می‌شود؟", "بله، برای اعضای جامعه در آرشیو قرار می‌گیرد."),
        ],
        "related": ["story-night", "first-step-workshop", "live-idea"],
    },
    {
        "slug": "open-source-intro", "title": "آشنایی با دنیای متن‌باز", "status": "past",
        "format": "inperson", "date": "۱۸ آبان ۱۴۰۵", "weekday": "دوشنبه", "time": "۱۸:۰۰ تا ۲۰:۰۰",
        "location": "تهران · خانهٔ نوآوری", "capacity": 240, "registered": 240, "attendees": 240,
        "iso": "2026-11-09T18:00:00+03:30", "end": "2026-11-09T20:00:00+03:30",
        "glyph": "{ }", "c1": "#0f3d3e", "c2": "#155e75",
        "description": "یک نشست ساده دربارهٔ اینکه «کد باز» چیست و چطور می‌شود در آن مشارکت کرد.",
        "lede": "یک نشست ساده دربارهٔ اینکه «کد باز» چیست و چطور می‌شود در آن مشارکت کرد؛ بدون پیش‌نیاز فنی و با مثال‌های واقعی از پروژه‌های جامعه.",
        "about": [
            "در این نشست دربارهٔ معنای متن‌باز، تفاوت آن با نرم‌افزار رایگان و راه‌های شروع مشارکت حرف زدیم. بیشتر سؤال‌ها حول این بود که «من که تازه‌کارم، چه کاری می‌توانم انجام دهم؟»",
            "مهمان‌ها چند نمونهٔ واقعی از اولین مشارکت‌هایشان آوردند؛ از اصلاح یک مستند تا نوشتن یک تست کوچک. پیام اصلی این بود که مشارکت لازم نیست بزرگ باشد.",
        ],
        "tags": ["متن‌باز", "مناسب تازه‌کارها", "حضوری"],
        "speakers": [
            ("پویا نیک‌پور", "مهندس زیرساخت", "پ", "#14b8a6", "#84cc16", "متن‌باز"),
            ("امیرحسین کریمی", "مهندس نرم‌افزار", "ا", "#1f9d8f", "#3fb950", "مشارکت"),
        ],
        "agenda": [
            ("18:00", "متن‌باز به زبان ساده", "پویا نیک‌پور · تعریف‌ها و باورهای اشتباه."),
            ("18:35", "اولین مشارکت من", "امیرحسین کریمی · از کجا شروع کرد و چه چیزی سخت بود."),
            ("19:10", "پرسش‌وپاسخ", "سؤال‌های حاضران دربارهٔ مشارکت."),
        ],
        "faq": [
            ("این رویداد برگزار شده است؟", "بله، این صفحه گزارش و اطلاعات رویداد را نشان می‌دهد."),
            ("ویدیو دارد؟", "ضبط جلسه برای اعضای جامعه در برنامه در دسترس است."),
        ],
        "recap": [
            "حدود ۲۴۰ نفر در این نشست شرکت کردند؛ بیشترشان تازه‌کار یا دانشجو بودند. جلسه با یک توضیح ساده از متن‌باز شروع شد و با مثال‌های واقعی از پروژه‌های DevTalks ادامه پیدا کرد.",
            "بازخوردها نشان داد که بزرگ‌ترین مانع، ترس از «کافی نبودن» است. مهمان‌ها تأکید کردند که اولین مشارکت می‌تواند کوچک باشد: یک مستند بهتر، یک تست ساده یا یک گزارش باگ.",
        ],
        "related": ["first-step-workshop", "women-in-tech", "community-picnic"],
    },
    {
        "slug": "women-in-tech", "title": "نشست بانوان در فناوری", "status": "past",
        "format": "online", "date": "۵ مهر ۱۴۰۵", "weekday": "یکشنبه", "time": "۱۸:۰۰ تا ۲۰:۰۰",
        "location": "پلتفرم اختصاصی DevTalks", "capacity": 180, "registered": 180, "attendees": 180,
        "iso": "2026-09-27T18:00:00+03:30", "end": "2026-09-27T20:00:00+03:30",
        "glyph": "◈", "c1": "#4a1d3f", "c2": "#7c2d12",
        "description": "گفت‌وگویی صمیمی دربارهٔ مسیر، چالش‌ها و فرصت‌های حضور بانوان در صنعت فناوری.",
        "lede": "گفت‌وگویی صمیمی دربارهٔ مسیر، چالش‌ها و فرصت‌های حضور بانوان در صنعت فناوری؛ با روایت‌های واقعی و پرسش‌وپاسخ آزاد.",
        "about": [
            "این نشست با هدف ساختن فضایی برای شنیدن تجربه‌های واقعی برگزار شد. مهمان‌ها از انتخاب رشته، اولین کار، مادری و مدیریت هم‌زمان و شبکه‌سازی حرف زدند.",
            "بخش مهمی از جلسه به پرسش‌های حاضران گذشت؛ از «چطور اعتمادبه‌نفس پیدا کنم؟» تا «چطور در مذاکرهٔ حقوق بهتر عمل کنم؟». پاسخ‌ها بر پایهٔ تجربه بود، نه کلیشه.",
        ],
        "tags": ["بانوان", "مسیر شغلی", "آنلاین"],
        "speakers": [
            ("نگار موسوی", "پژوهشگر داده", "ن", "#f778ba", "#d29922", "مسیر پژوهش"),
            ("سارا احمدی", "طراح تجربهٔ کاربری", "س", "#2f81f7", "#a371f7", "طراحی و تیم"),
            ("مریم رستمی", "مدیر جامعه", "م", "#0e7490", "#3fb950", "جامعه"),
        ],
        "agenda": [
            ("18:00", "خوش‌آمد", "معرفی مهمان‌ها و چارچوب گفت‌وگو."),
            ("18:15", "مسیر من", "روایت سه مهمان از شروع و ادامه دادن."),
            ("19:00", "پرسش‌وپاسخ", "سؤال‌های حاضران."),
        ],
        "faq": [
            ("این رویداد برگزار شده است؟", "بله، این صفحه اطلاعات و خلاصهٔ آن را نشان می‌دهد."),
            ("ضبط جلسه در دسترس است؟", "برای اعضای جامعه، بله."),
        ],
        "recap": [
            "نشست بانوان در فناوری با حضور ۱۸۰ نفر برگزار شد. فضای جلسه صمیمی بود و بخش زیادی از زمان به پرسش‌وپاسخ گذشت.",
            "یکی از نکات پرتکرار این بود که داشتن یک شبکهٔ حمایتی، مسیر را بسیار قابل‌تحمل‌تر می‌کند. چند نفر بعد از جلسه درخواست گروه ادامهٔ گفت‌وگو دادند.",
        ],
        "related": ["open-source-intro", "story-night", "community-picnic"],
    },
    {
        "slug": "community-picnic", "title": "پیک‌نیک جامعه", "status": "past",
        "format": "inperson", "date": "۲۰ شهریور ۱۴۰۵", "weekday": "جمعه", "time": "۱۰:۰۰ تا ۱۶:۰۰",
        "location": "پارک لاله · تهران", "capacity": 320, "registered": 320, "attendees": 320,
        "iso": "2026-09-11T10:00:00+03:30", "end": "2026-09-11T16:00:00+03:30",
        "glyph": "☀", "c1": "#3f1d38", "c2": "#9a3412",
        "description": "یک روز بیرون از فضای کار؛ بازی، غذا و آشنایی خانواده‌های DevTalks.",
        "lede": "یک روز بیرون از فضای کار؛ بازی، غذا و آشنایی خانواده‌های DevTalks. بدون لپ‌تاپ، بدون اسلاید و بدون عجله.",
        "about": [
            "پیک‌نیک جامعه یک رویداد غیررسمی بود تا اعضا و خانواده‌هایشان در فضایی آرام کنار هم باشند. بازی‌های گروهی، غذای مشترک و کلی گفت‌وگوی غیرفنی بخش‌های اصلی روز بودند.",
            "برای بسیاری از اعضا، این اولین باری بود که هم‌گروهی‌هایشان را بیرون از فضای آنلاین می‌دیدند. بازخوردها نشان داد که چنین رویدادهایی در ساختن رابطهٔ انسانی مؤثرند.",
        ],
        "tags": ["دورهمی", "خانواده", "حضوری"],
        "speakers": [
            ("مریم رستمی", "میزبان جامعه", "م", "#0e7490", "#3fb950", "میزبانی"),
        ],
        "agenda": [
            ("10:00", "گردهمایی و صبحانه", "شروع آرام روز و آشنایی."),
            ("11:30", "بازی‌های گروهی", "بازی‌های سبک برای همهٔ سنین."),
            ("13:00", "ناهار مشترک", "غذا و گفت‌وگوی آزاد."),
            ("15:00", "عکس یادگاری", "ثبت یک روز خوب."),
        ],
        "faq": [
            ("این رویداد برگزار شده است؟", "بله، این صفحه اطلاعات و خلاصهٔ آن را نشان می‌دهد."),
            ("برای خانواده بود؟", "بله، اعضا می‌توانستند با خانواده یا دوستانشان بیایند."),
        ],
        "recap": [
            "بیش از ۳۲۰ نفر در پیک‌نیک جامعه شرکت کردند. روز با صبحانه و آشنایی شروع شد و تا بعدازظهر با بازی و گفت‌وگو ادامه داشت.",
            "بخش محبوب روز، بازی‌های گروهی بود که آدم‌ها را از نقش‌های کاری خارج و به هم نزدیک‌تر کرد. چند تیم پروژه هم بعد از این رویداد شکل گرفت.",
        ],
        "related": ["open-source-intro", "autumn-meetup", "women-in-tech"],
    },
    {
        "slug": "first-step-workshop", "title": "کارگاه اولین قدم", "status": "past",
        "format": "online", "date": "۱۲ مرداد ۱۴۰۵", "weekday": "دوشنبه", "time": "۱۷:۰۰ تا ۱۹:۰۰",
        "location": "پلتفرم اختصاصی DevTalks", "capacity": 90, "registered": 90, "attendees": 90,
        "iso": "2026-08-03T17:00:00+03:30", "end": "2026-08-03T19:00+03:30",
        "glyph": "→", "c1": "#1e1b4b", "c2": "#0e7490",
        "description": "برای کسانی که می‌خواستند شروع کنند اما نمی‌دانستند از کجا؛ با تمرین‌های کوچک و عملی.",
        "lede": "برای کسانی که می‌خواستند شروع کنند اما نمی‌دانستند از کجا؛ با تمرین‌های کوچک و عملی و بدون اصطلاح‌های پیچیده.",
        "about": [
            "این کارگاه برای افرادی طراحی شد که در نقطهٔ صفر ایستاده‌اند. به‌جای صحبت کلی دربارهٔ «یادگیری»، هر شرکت‌کننده یک قدم کوچک و مشخص برای هفتهٔ بعد انتخاب کرد.",
            "تمرین‌ها ساده بودند: انتخاب یک موضوع، پیدا کردن یک همراه و تعیین یک کار ۳۰ دقیقه‌ای. هدف این بود که شروع کردن کمتر ترسناک به نظر برسد.",
        ],
        "tags": ["شروع مسیر", "کارگاه", "تازه‌کارها"],
        "speakers": [
            ("هستی رضایی", "نویسنده و راهنمای مسیر", "ه", "#2f81f7", "#a371f7", "شروع"),
            ("حسین رضایی", "معلم و تولیدکنندهٔ محتوا", "ح", "#14b8a6", "#84cc16", "یادگیری"),
        ],
        "agenda": [
            ("17:00", "چرا شروع کردن سخت است؟", "گفت‌وگوی کوتاه دربارهٔ ترس‌ها و انتظارات."),
            ("17:25", "تمرین: انتخاب یک قدم", "هر نفر یک کار کوچک برای هفتهٔ آینده انتخاب می‌کند."),
            ("18:00", "همراه پیدا کن", "معرفی و گروه‌بندی برای همراهی."),
            ("18:30", "پرسش‌وپاسخ", "سؤال‌های آزاد."),
        ],
        "faq": [
            ("این رویداد برگزار شده است؟", "بله، این صفحه اطلاعات و خلاصهٔ آن را نشان می‌دهد."),
            ("جزوه دارد؟", "بله، خلاصهٔ تمرین‌ها برای اعضای جامعه در برنامه در دسترس است."),
        ],
        "recap": [
            "کارگاه اولین قدم با ۹۰ نفر برگزار شد. بیشتر شرکت‌کنندگان گفتند که مشکلشان ندانستن موضوع نبود؛ ترس از شروع کردن بود.",
            "در پایان، هر نفر یک قدم کوچک برای هفتهٔ بعد انتخاب کرد. چند گروه همراهی هم بعد از کارگاه شکل گرفتند تا ادامهٔ مسیر راحت‌تر باشد.",
        ],
        "related": ["open-source-intro", "resume-workshop", "story-night"],
    },
]

EVENT_BY_SLUG = {event["slug"]: event for event in EVENTS}
STATUS_LABEL = {"live": "در حال برگزاری", "upcoming": "ثبت‌نام باز", "past": "برگزار شد"}


def event_page(event: dict) -> str:
    slug = event["slug"]
    is_past = event["status"] == "past"
    is_live = event["status"] == "live"
    fmt_label = "آنلاین" if event["format"] == "online" else "حضوری"
    fmt_badge = (
        f'<span class="badge green"><i data-icon="globe" class="icon-xs"></i> {fmt_label}</span>'
        if event["format"] == "online"
        else f'<span class="badge orange"><i data-icon="map-pin" class="icon-xs"></i> {fmt_label}</span>'
    )
    status_badge = (
        '<span class="badge solid"><span class="dot"></span> در حال برگزاری</span>'
        if is_live else
        ('<span class="badge"><i data-icon="archive" class="icon-xs"></i> برگزار شد</span>' if is_past
         else '<span class="badge green"><span class="dot"></span> ثبت‌نام باز</span>')
    )
    filled = event.get("attendees", event["registered"])
    percent = 100 if is_past else min(100, round(filled / event["capacity"] * 100))
    left = max(0, event["capacity"] - event["registered"])
    speakers = event.get("speakers", [])
    avatars = "".join(
        f'<span class="av" style="--a1:{a1};--a2:{a2}">{initial}</span>' for _, _, initial, a1, a2, _ in speakers
    )
    speaker_names = "، ".join(name for name, *_ in speakers)
    about_html = "".join(f"<p>{paragraph}</p>" for paragraph in event["about"])
    tags_html = "".join(f'<span class="tag plain">{esc(tag)}</span>' for tag in event["tags"])
    agenda_html = "".join(
        f'''<div class="agenda-item">
              <div class="agenda-time">{time}</div>
              <div><div class="agenda-title">{title}</div><div class="agenda-desc">{desc}</div></div>
            </div>''' for time, title, desc in event["agenda"]
    )
    speakers_html = "".join(
        f'''<div class="speaker" style="border:0;padding:0;display:flex;flex-direction:column;align-items:flex-start;gap:7px">
              <span class="avatar lg" style="--a1:{a1};--a2:{a2}">{initial}</span>
              <div><b>{name}</b><span>{role}</span></div>
              <span class="tag plain">{tag}</span>
            </div>''' for name, role, initial, a1, a2, tag in speakers
    )
    faq_html = "".join(
        f'''<details{" open" if i == 0 else ""}>
              <summary><i data-icon="info" class="icon-sm" style="color:var(--accent)"></i> {q}<i data-icon="plus" class="icon-sm plus"></i></summary>
              <div class="faq-body">{a}</div>
            </details>''' for i, (q, a) in enumerate(event["faq"])
    )
    related_html = "".join(
        f'''<a class="post-row" href="{related}.html" style="padding:8px 0;grid-template-columns:1fr">
              <div><div class="post-title" style="font-size:11.5px">{EVENT_BY_SLUG[related]["title"]}</div><div class="post-kicker" style="margin:2px 0 0">{EVENT_BY_SLUG[related]["date"]} · {EVENT_BY_SLUG[related]["time"].split(" تا ")[0]}</div></div>
            </a>''' for related in event.get("related", []) if related in EVENT_BY_SLUG
    )
    recap_html = ""
    if is_past and event.get("recap"):
        recap_html = f'''
        <section class="event-recap" id="recap" style="margin-top:16px">
          <span class="kicker">event recap</span>
          <h2>گزارش رویداد</h2>
          {''.join(f'<p>{p}</p>' for p in event["recap"])}
          <div class="meta-row">
            <span class="item"><i data-icon="users" class="icon-xs"></i> {to_fa(event.get("attendees", 0))} نفر شرکت کردند</span>
            <span class="item"><i data-icon="calendar" class="icon-xs"></i> {event["date"]}</span>
            <span class="item"><i data-icon="check-circle" class="icon-xs"></i> برگزار شد</span>
          </div>
        </section>'''

    if is_past:
        reg_box = f'''
              <div class="price"><b>برگزار شد</b><span>{to_fa(event.get("attendees", 0))} نفر شرکت کردند</span></div>
              <div class="meta"><span>بازخورد حاضران</span><b>۴.۸ / ۵</b></div>
              <div class="progress green"><span style="width:100%"></span></div>
              <a class="btn block" href="#recap" style="margin-top:11px">خواندن گزارش رویداد <i data-icon="arrow-down" class="icon-sm"></i></a>
              <a class="btn block ghost sm" style="margin-top:6px" href="{BASE}events.html#past"><i data-icon="calendar" class="icon-sm"></i> همهٔ رویدادهای برگزارشده</a>
              <div class="reg-note">این رویداد تمام شده و صفحهٔ آن برای همه قابل مشاهده است.</div>'''
    else:
        countdown = ""
        if not is_live:
            countdown = f'''
                <div class="mono" style="font-size:9px;letter-spacing:.12em;color:var(--muted);margin-bottom:5px;direction:ltr">STARTS IN</div>
                <div class="countdown" data-countdown="{event["iso"]}" style="margin-bottom:14px">
                  <div class="cd"><b data-cd="d">۰۰</b><span>روز</span></div>
                  <div class="cd"><b data-cd="h">۰۰</b><span>ساعت</span></div>
                  <div class="cd"><b data-cd="m">۰۰</b><span>دقیقه</span></div>
                  <div class="cd"><b data-cd="s">۰۰</b><span>ثانیه</span></div>
                </div>'''
        else:
            countdown = '<div class="badge solid" style="width:100%;justify-content:center;margin-bottom:12px"><span class="dot"></span> همین حالا در حال برگزاری</div>'
        reg_box = f'''
              <div class="price"><b>رایگان</b><span>برای اعضای DevTalks</span></div>
              <div class="meta"><span>ظرفیت باقی‌مانده</span><b>{to_fa(left)} صندلی</b></div>
              <div class="progress" style="margin-bottom:14px"><span style="width:{percent}%"></span></div>
              {countdown}
              <a class="btn primary block" href="{BASE}login.html" data-auth-gate data-next="app/event.html">ثبت‌نام در رویداد <i data-icon="arrow-left" class="icon-sm"></i></a>
              <button class="btn block ghost sm" style="margin-top:6px" data-toast="فایل تقویم پس از ورود به برنامه در دسترس است"><i data-icon="calendar" class="icon-sm"></i> افزودن به تقویم</button>
              <div class="reg-note">مشاهدهٔ رویداد آزاد است؛ برای ثبت‌نام باید عضو باشی.</div>'''

    register_section = ""
    if not is_past:
        register_section = f'''
          <section class="section" id="register">
            <div class="public-gate">
              <span class="icon-tile"><i data-icon="ticket"></i></span>
              <div class="gate-copy"><b>ثبت‌نام رایگان، مخصوص اعضای جامعه</b><p>برای رزرو صندلی و دریافت لینک جلسه باید وارد حساب شوی. مشاهدهٔ اطلاعات رویداد برای همه آزاد است.</p></div>
              <a class="btn primary" href="{BASE}login.html" data-auth-gate data-next="app/event.html">ورود و ثبت‌نام</a>
            </div>
          </section>'''

    content = f'''
<div class="content-crumb">
  <a href="{BASE}events.html"><i data-icon="arrow-right" class="icon-xs"></i> رویدادها</a>
  <span class="sep">/</span><span class="current">{esc(event["date"])}</span>
</div>

<section class="event-hero">
  <div class="event-hero-inner">
    <div>
      <div class="chips">{status_badge}{fmt_badge}<span class="badge"><i data-icon="ticket" class="icon-xs"></i> رایگان</span></div>
      <h1>{esc(event["title"])}</h1>
      <p class="lede">{esc(event["lede"])}</p>
      <div class="event-facts">
        <span><i data-icon="calendar"></i> {esc(event["date"])} · {esc(event["weekday"])}</span>
        <span><i data-icon="clock"></i> {esc(event["time"])}</span>
        <span><i data-icon="map-pin"></i> {esc(event["location"])}</span>
        <span><i data-icon="users"></i> {to_fa(event.get("attendees", event["registered"]))} نفر</span>
      </div>
      <div style="display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-top:18px">
        <div class="avatars-lg" title="سخنرانان">{avatars}</div>
        <span style="font-size:10.5px;color:var(--muted)">با {esc(speaker_names)}</span>
      </div>
    </div>
    <div class="reg-box">{reg_box}</div>
  </div>
</section>

<div class="event-layout">
  <div>
    <section class="panel" id="about">
      <div class="panel-head"><i data-icon="info"></i> دربارهٔ این رویداد</div>
      <div class="panel-body">
        <div class="prose" style="font-size:12.5px;line-height:2">{about_html}</div>
        <div class="chips" style="margin-top:8px">{tags_html}</div>
      </div>
    </section>

    <section class="panel" id="agenda" style="margin-top:16px">
      <div class="panel-head"><i data-icon="clock"></i> برنامهٔ رویداد <span class="end badge">{len(event["agenda"])} بخش</span></div>
      <div class="panel-body"><div class="agenda">{agenda_html}</div></div>
    </section>

    <section class="panel" id="speakers" style="margin-top:16px">
      <div class="panel-head"><i data-icon="users"></i> سخنرانان و میزبان‌ها</div>
      <div class="panel-body speaker-grid">{speakers_html}</div>
    </section>

    <section class="panel" id="faq" style="margin-top:16px">
      <div class="panel-head"><i data-icon="message-square"></i> سؤال‌های متداول</div>
      <div class="panel-body"><div class="faq">{faq_html}</div></div>
    </section>
    {recap_html}
  </div>

  <aside class="profile-aside">
    <section class="panel">
      <div class="panel-head"><i data-icon="info"></i> اطلاعات سریع</div>
      <div class="panel-body">
        <div class="fact-list">
          <div class="fact"><i data-icon="calendar"></i> <b>{esc(event["date"])}</b> · {esc(event["weekday"])}</div>
          <div class="fact"><i data-icon="clock"></i> {esc(event["time"])}</div>
          <div class="fact"><i data-icon="map-pin"></i> {esc(event["location"])}</div>
          <div class="fact"><i data-icon="globe"></i> {fmt_label}</div>
          <div class="fact"><i data-icon="users"></i> {to_fa(event.get("attendees", event["registered"]))} نفر</div>
          <div class="fact"><i data-icon="ticket"></i> رایگان · {'بدون نیاز به ثبت‌نام' if is_past else 'نیاز به ثبت‌نام'}</div>
        </div>
        <div class="divider"></div>
        <div style="font-size:10px;color:var(--muted);margin-bottom:6px">اشتراک‌گذاری</div>
        <div class="chips">
          <button class="icon-btn" data-copy="{SITE}/events/{slug}.html" aria-label="کپی لینک" title="کپی لینک"><i data-icon="link" class="icon-sm"></i></button>
          <button class="icon-btn" data-toast="لینک رویداد آمادهٔ اشتراک‌گذاری است" aria-label="اشتراک‌گذاری" title="اشتراک‌گذاری"><i data-icon="send" class="icon-sm"></i></button>
          <a class="icon-btn" href="{BASE}events.html" aria-label="همهٔ رویدادها" title="همهٔ رویدادها"><i data-icon="calendar" class="icon-sm"></i></a>
        </div>
      </div>
    </section>

    <section class="panel">
      <div class="panel-head"><i data-icon="sparkles"></i> رویدادهای مرتبط</div>
      <div class="panel-body" style="display:flex;flex-direction:column;gap:8px">{related_html}</div>
    </section>
  </aside>
</div>

{register_section}'''

    canonical = f"{SITE}/events/{slug}.html"
    jsonld = {
        "@context": "https://schema.org",
        "@type": "Event",
        "name": event["title"],
        "description": event["description"],
        "startDate": event["iso"],
        "endDate": event["end"],
        "eventStatus": "https://schema.org/EventScheduled",
        "eventAttendanceMode": (
            "https://schema.org/OnlineEventAttendanceMode"
            if event["format"] == "online"
            else "https://schema.org/OfflineEventAttendanceMode"
        ),
        "location": {
            "@type": "Place",
            "name": event["location"],
            "address": {"@type": "PostalAddress", "addressCountry": "IR"},
        },
        "organizer": {"@type": "Organization", "name": "DevTalks", "url": SITE},
        "offers": {
            "@type": "Offer",
            "price": "0",
            "priceCurrency": "IRR",
            "availability": "https://schema.org/InStock",
            "url": canonical,
        },
        "url": canonical,
    }
    return page(event["title"], event["description"], canonical, "events", content, jsonld, "event")



# ---------------------------------------------------------------------------
# Projects
# ---------------------------------------------------------------------------

PROJECTS = [
    {
        "slug": "taash", "name": "تاش", "owner": "devtalks / taash",
        "license": "MIT License", "status": "فعال", "statusClass": "green", "icon": "layers",
        "category": "product", "tags": ["design-system", "rtl", "react", "a11y", "typescript"],
        "description": "دیزاین سیستم راست‌چین، دسترس‌پذیر و بدون وابستگی اضافه برای محصولات فارسی.",
        "long": "تاش یک جعبه‌ابزار کامل برای ساخت رابط‌های فارسی است: توکن‌های طراحی، کامپوننت‌های ساده، الگوهای RTL و مستنداتی که واقعاً به کار می‌آید. تمرکز ما روی دسترس‌پذیری و سازگاری با فونت‌های فارسی است.",
        "impact": "به کار رفته در ۴۰+ محصول فارسی",
        "stars": 2140, "forks": 148, "watches": 32, "issuesCount": 12, "pullsCount": 3,
        "updated": "۲ روز پیش", "language": "TypeScript", "languageDot": "ts",
        "langs": [("TypeScript", 92, "ts"), ("CSS", 5, "css"), ("Markdown", 3, "md")],
        "team": 14, "website": "taash.dev", "websiteLabel": "taash.dev",
        "why": "بیشتر دیزاین سیستم‌های مشهور برای زبان‌های LTR ساخته شده‌اند. تاش از روز اول برای فارسی، راست‌چین و فونت‌های فارسی طراحی شد تا تیم‌ها مجبور نباشند هر بار از صفر شروع کنند.",
        "features": ["۴۸ کامپوننت پایه با پشتیبانی کامل RTL", "توکن‌های رنگ و فاصله برای تم روشن و تاریک", "مستندات فارسی همراه با مثال‌های قابل کپی", "تست دسترس‌پذیری و ناوبری با صفحه‌کلید"],
        "stack": ["React و TypeScript", "CSS Custom Properties", "Vitest و Playwright", "Storybook برای مستندات"],
        "contrib": "برای شروع، یک ایشوی خوب برای تازه‌کارها انتخاب کن، مخزن را فورک کن و تغییر کوچکت را با تست بفرست. ریویو حداکثر ۴۸ ساعت طول می‌کشد.",
        "files": [(".github/", "ci: add playwright smoke tests", "۳ روز پیش"), ("packages/", "feat(tokens): semantic color scale", "۲ روز پیش"), ("apps/docs/", "docs: rtl spacing guide", "۴ روز پیش"), ("README.md", "docs: contribution flow", "۲ روز پیش"), ("package.json", "chore: release v2.4.0", "۱ هفته پیش"), ("CONTRIBUTING.md", "docs: add good first issues", "۲ هفته پیش"), ("LICENSE", "chore: MIT license", "۱ سال پیش")],
        "releases": [("v2.4.0", "Semantic tokens & dark mode", "۲ روز پیش", "توکن‌های معنایی رنگ، پشتیبانی کامل از تم تاریک و ۱۲ کامپوننت به‌روزشده."), ("v2.3.1", "RTL Select hotfix", "۳ هفته پیش", "رفع باگ جهت منو در حالت RTL و بهبود ناوبری با صفحه‌کلید."), ("v2.3.0", "DatePicker + Jalali utils", "۲ ماه پیش", "انتخاب تاریخ با تقویم جلالی و فرمت‌های فارسی.")],
        "issues": [("فوکوس در Select هنگام باز شدن منو در RTL", "#482 · سارا احمدی · ۲ روز پیش · ۳ نظر", ["good first issue", "a11y"]), ("DataTable در حالت خالی ارتفاع صفحه را نگه نمی‌دارد", "#479 · رضا شریفی · ۳ روز پیش · ۵ نظر", ["bug", "ui"]), ("پشتیبانی از font-feature-settings برای اعداد فارسی", "#476 · پویا نیک‌پور · ۵ روز پیش · ۸ نظر", ["enhancement", "typography"])],
        "pulls": [("feat(tokens): semantic color scale for dark mode", "#485 · سارا احمدی · ۲ روز پیش · +۱۸۴ −۳۲", ["ready for review"]), ("fix(select): logical properties for menu placement", "#482 · رضا شریفی · ۴ روز پیش · +۶۲ −۱۸", ["changes requested"]), ("docs(rtl): spacing and reading direction guide", "#478 · پویا نیک‌پور · ۶ روز پیش · +۲۱۰", ["approved"])],
    },
    {
        "slug": "porseman", "name": "پرسمان", "owner": "devtalks / porseman",
        "license": "Apache-2.0", "status": "پژوهشی", "statusClass": "accent", "icon": "database",
        "category": "data", "tags": ["rag", "llm", "nlp", "persian", "python"],
        "description": "دستیار جست‌وجو در اسناد فارسی؛ پاسخ را از دل متن‌ها پیدا می‌کند و منبعش را نشان می‌دهد.",
        "long": "پرسمان یک پایپ‌لاین جستجوی معنایی برای اسناد فارسی است. متن‌ها را تکه‌تکه می‌کند، امبدینگ می‌سازد، پاسخ را با استناد به منبع برمی‌گرداند و کیفیت پاسخ را می‌سنجد. هدف، ساختن یک ابزار قابل‌اعتماد برای پژوهشگرها و تیم‌های فارسی‌زبان است.",
        "impact": "پاسخ سریع‌تر برای پژوهشگرها و تیم‌ها",
        "stars": 980, "forks": 64, "watches": 21, "issuesCount": 9, "pullsCount": 2,
        "updated": "۳ روز پیش", "language": "Python", "languageDot": "py",
        "langs": [("Python", 88, "py"), ("Markdown", 8, "md"), ("TypeScript", 4, "ts")],
        "team": 9, "website": "porseman.dev", "websiteLabel": "porseman.dev",
        "why": "جستجوی معمولی روی اسناد فارسی، به شکل نوشتاری کلمات وابسته است. پرسمان با جستجوی معنایی و ارزیابی پاسخ، تلاش می‌کند سؤال‌های واقعی کاربران را بهتر پاسخ دهد.",
        "features": ["تکه‌بندی هوشمند متن‌های فارسی", "جستجوی معنایی با امبدینگ‌های چندزبانه", "پاسخ همراه با استناد به منبع", "داشبورد ارزیابی کیفیت پاسخ"],
        "stack": ["Python", "PyTorch", "FastAPI", "PostgreSQL و pgvector"],
        "contrib": "اگر با NLP فارسی، ارزیابی مدل یا ساخت رابط‌های داده کار می‌کنی، خوش آمدی. برای شروع به ایشوهای برچسب research یا good first issue سر بزن.",
        "files": [("pipeline/", "feat(chunking): Persian sentence splitter", "۳ روز پیش"), ("evaluation/", "test: add citation checks", "۵ روز پیش"), ("api/", "feat(api): source references", "۱ هفته پیش"), ("README.md", "docs: evaluation guide", "۴ روز پیش"), ("requirements.txt", "chore: pin embedding model", "۲ هفته پیش"), ("LICENSE", "chore: Apache-2.0", "۱ سال پیش")],
        "releases": [("v1.2.0", "Citation-aware answers", "۱ هفته پیش", "پاسخ‌ها حالا منبع و بازهٔ متن مرتبط را نشان می‌دهند."), ("v1.1.0", "Persian chunking", "۱ ماه پیش", "بهبود تکه‌بندی جملات فارسی و کاهش قطع نیمه‌جمله.")],
        "issues": [("دقت پایین در اسناد با جدول‌های پیچیده", "#88 · نگار موسوی · ۲ روز پیش · ۴ نظر", ["research"]), ("افزودن ارزیابی انسانی به داشبورد", "#81 · الهام صادقی · ۱ هفته پیش · ۲ نظر", ["enhancement"]), ("بهبود مستندات نصب محلی", "#76 · حسین رضایی · ۲ هفته پیش · ۱ نظر", ["good first issue", "docs"])],
        "pulls": [("feat(eval): add citation coverage metric", "#92 · نگار موسوی · ۳ روز پیش · +۱۴۰ −۲۲", ["ready for review"]), ("fix(api): handle empty source ranges", "#89 · پویا نیک‌پور · ۵ روز پیش · +۳۴ −۹", ["approved"])],
    },
    {
        "slug": "madar", "name": "مدار", "owner": "devtalks / madar",
        "license": "MIT License", "status": "فعال", "statusClass": "green", "icon": "calendar-check",
        "category": "product", "tags": ["events", "go", "ticketing", "community"],
        "description": "پلتفرم رویدادهای جامعه؛ ثبت‌نام، بلیت، ظرفیت و پخش آنلاین را ساده می‌کند.",
        "long": "مدار زیرساخت رویدادهای DevTalks است: صفحهٔ رویداد، ثبت‌نام، مدیریت ظرفیت، بلیت، یادآوری و پخش آنلاین. هدف این است که تیم برگزاری به‌جای درگیری با ابزار، روی تجربهٔ مهمان‌ها تمرکز کند.",
        "impact": "میزبانی ۲۴ رویداد بدون دردسر",
        "stars": 890, "forks": 57, "watches": 18, "issuesCount": 7, "pullsCount": 2,
        "updated": "این هفته", "language": "Go", "languageDot": "go",
        "langs": [("Go", 84, "go"), ("TypeScript", 10, "ts"), ("CSS", 6, "css")],
        "team": 8, "website": "madar.devtalks.ir", "websiteLabel": "madar.devtalks.ir",
        "why": "ابزارهای عمومی رویداد، برای جامعهٔ ما زیادی پیچیده و کم‌انعطاف بودند. مدار با تمرکز روی نیازهای واقعی رویدادهای DevTalks ساخته شد و حالا می‌تواند به دیگر جوامع هم کمک کند.",
        "features": ["ثبت‌نام و مدیریت ظرفیت", "بلیت دیجیتال و یادآوری خودکار", "صفحهٔ عمومی رویداد", "پخش آنلاین و آرشیو ویدیو"],
        "stack": ["Go", "PostgreSQL", "Redis", "Next.js برای پنل"],
        "contrib": "برای مشارکت می‌توانی از تجربهٔ کاربری، مستندات یا تست‌ها شروع کنی. ایشوهای مربوط به دسترسی‌پذیری برای تازه‌کارها مناسب‌اند.",
        "files": [("cmd/", "feat(ticket): add check-in endpoint", "۱ روز پیش"), ("internal/", "fix(capacity): race condition", "۴ روز پیش"), ("web/", "feat(panel): attendee filters", "۶ روز پیش"), ("README.md", "docs: local setup", "۱ هفته پیش"), ("docker-compose.yml", "chore: add redis healthcheck", "۲ هفته پیش"), ("LICENSE", "chore: MIT license", "۱ سال پیش")],
        "releases": [("v1.6.0", "Check-in & reminders", "۳ روز پیش", "ورود سریع مهمان‌ها و یادآوری خودکار یک روز قبل."), ("v1.5.0", "Live room", "۱ ماه پیش", "اتاق پخش آنلاین و مدیریت دسترسی مهمان‌ها.")],
        "issues": [("افزودن امکان لغو ثبت‌نام از ایمیل", "#204 · مریم رستمی · ۲ روز پیش · ۳ نظر", ["enhancement"]), ("نمایش ظرفیت باقی‌مانده در صفحهٔ رویداد", "#198 · رضا شریفی · ۵ روز پیش · ۱ نظر", ["good first issue", "ui"]), ("تست بار برای ثبت‌نام هم‌زمان", "#191 · امیرحسین کریمی · ۱ هفته پیش · ۴ نظر", ["tests"])],
        "pulls": [("feat(ticket): QR check-in flow", "#210 · امیرحسین کریمی · ۱ روز پیش · +۲۲۰ −۳۰", ["ready for review"]), ("fix(web): mobile registration form", "#206 · سارا احمدی · ۴ روز پیش · +۴۸ −۱۲", ["approved"])],
    },
    {
        "slug": "najva", "name": "نجوا", "owner": "devtalks / najva",
        "license": "MIT License", "status": "نیازمند کمک", "statusClass": "orange", "icon": "terminal",
        "category": "infra", "tags": ["cli", "tui", "http", "go"],
        "description": "ابزاری سبک برای کار با سرویس‌های اینترنتی از داخل ترمینال؛ کارهای روزمره را سریع‌تر می‌کند.",
        "long": "نجوا یک کلاینت HTTP با رابط ترمینالی است؛ جایگزینی سبک برای ابزارهایی مثل curl و httpie با تجربهٔ کاربری بهتر. هدف این است که کارهای روزمرهٔ مهندسان بدون ترک ترمینال سریع‌تر و خواناتر انجام شود.",
        "impact": "استفادهٔ روزانه توسط تیم‌های فنی",
        "stars": 1420, "forks": 92, "watches": 26, "issuesCount": 8, "pullsCount": 1,
        "updated": "۴ روز پیش", "language": "Go", "languageDot": "go",
        "langs": [("Go", 91, "go"), ("Shell", 5, "other"), ("Markdown", 4, "md")],
        "team": 6, "website": "najva.dev", "websiteLabel": "najva.dev",
        "why": "ابزارهای HTTP ترمینالی قدرتمندند، اما خروجی و تعاملشان همیشه خوانا نیست. نجوا تلاش می‌کند همان قدرت را با رابط تمیزتر، تاریخچهٔ درخواست‌ها و پشتیبانی بهتر از JSON ارائه دهد.",
        "features": ["درخواست HTTP با خروجی رنگی و خوانا", "تاریخچه و ذخیرهٔ درخواست‌های پرتکرار", "ویرایشگر JSON داخل ترمینال", "پشتیبانی از محیط‌های مختلف"],
        "stack": ["Go", "Bubble Tea", "Cobra", "SQLite"],
        "contrib": "این پروژه برای کسانی که عاشق ابزارهای ترمینالی هستند جای خوبی است. ایشوهای مربوط به مستندات و تست‌ها برای شروع مناسب‌اند.",
        "files": [("cmd/", "feat(history): fuzzy search", "۴ روز پیش"), ("internal/", "fix(json): unicode rendering", "۱ هفته پیش"), ("docs/", "docs: environment variables", "۲ هفته پیش"), ("README.md", "docs: demo gif", "۱ هفته پیش"), ("go.mod", "chore: bump bubbletea", "۳ هفته پیش"), ("LICENSE", "chore: MIT license", "۱ سال پیش")],
        "releases": [("v0.9.0", "History & environments", "۲ هفته پیش", "جستجوی تاریخچه و پشتیبانی از محیط‌های جداگانه."), ("v0.8.2", "Unicode fix", "۱ ماه پیش", "رفع نمایش کاراکترهای فارسی در خروجی JSON.")],
        "issues": [("افزودن خروجی JSON خالص برای اسکریپت‌ها", "#156 · پویا نیک‌پور · ۳ روز پیش · ۲ نظر", ["enhancement"]), ("نمایش بهتر خطاهای شبکه", "#151 · رضا شریفی · ۶ روز پیش · ۱ نظر", ["good first issue", "ux"]), ("مستندات کامل برای نصب روی ویندوز", "#147 · حسین رضایی · ۱ هفته پیش · ۳ نظر", ["docs"])],
        "pulls": [("feat(output): raw JSON mode", "#160 · پویا نیک‌پور · ۲ روز پیش · +۱۱۰ −۱۸", ["ready for review"])],
    },
    {
        "slug": "karavan", "name": "کاروان", "owner": "devtalks / karavan",
        "license": "CC-BY-4.0", "status": "فعال", "statusClass": "green", "icon": "compass",
        "category": "education", "tags": ["learning", "persian", "guides", "community"],
        "description": "راهنمای مسیر یادگیری برای تازه‌کارها؛ مسیرهای کوتاه، منابع فارسی و قدم‌های عملی.",
        "long": "کاروان مجموعه‌ای از مسیرهای یادگیری فارسی است؛ برای کسانی که نمی‌دانند از کجا شروع کنند. هر مسیر شامل چند قدم کوچک، منابع پیشنهادی و یک تمرین عملی است تا یادگیری به جای تماشا کردن، به ساختن برسد.",
        "impact": "همراه ۳۰۰+ تازه‌کار در شروع مسیر",
        "stars": 430, "forks": 38, "watches": 15, "issuesCount": 5, "pullsCount": 2,
        "updated": "۶ روز پیش", "language": "TypeScript", "languageDot": "ts",
        "langs": [("TypeScript", 55, "ts"), ("Markdown", 40, "md"), ("CSS", 5, "css")],
        "team": 11, "website": "karavan.devtalks.ir", "websiteLabel": "karavan.devtalks.ir",
        "why": "بیشتر منابع آموزشی فارسی پراکنده‌اند و ترتیب مشخصی ندارند. کاروان این پراکندگی را به مسیرهای کوتاه و قابل‌دنبال‌کردن تبدیل می‌کند.",
        "features": ["۱۸ مسیر یادگیری برای نقش‌های مختلف", "منابع فارسی و انگلیسی با توضیح", "تمرین‌های کوچک بعد از هر مرحله", "امکان پیشنهاد مسیر جدید توسط اعضا"],
        "stack": ["Next.js", "TypeScript", "Markdown", "MDX"],
        "contrib": "اگر تجربهٔ یادگیری یا آموزش داری، می‌توانی مسیر جدید پیشنهاد بدهی یا یک مسیر موجود را بهتر کنی. ایشوهای content برای شروع مناسب‌اند.",
        "files": [("paths/", "feat(path): frontend starter", "۶ روز پیش"), ("components/", "fix(toc): mobile sticky", "۱ هفته پیش"), ("content/", "docs: add first-project guide", "۴ روز پیش"), ("README.md", "docs: contribution guide", "۲ هفته پیش"), ("package.json", "chore: bump next", "۳ هفته پیش"), ("LICENSE", "chore: CC-BY-4.0", "۱ سال پیش")],
        "releases": [("v1.3.0", "New learning paths", "۱ هفته پیش", "سه مسیر تازه برای طراحی، داده و مدیریت محصول."), ("v1.2.0", "Progress tracking", "۱ ماه پیش", "ذخیرهٔ پیشرفت مسیرها در مرورگر.")],
        "issues": [("افزودن مسیر «شروع Designing»", "#64 · الهام صادقی · ۲ روز پیش · ۲ نظر", ["content"]), ("بهبود متن مسیر فرانت‌اند برای تازه‌کارها", "#59 · هستی رضایی · ۵ روز پیش · ۱ نظر", ["good first issue", "content"]), ("لینک‌های شکسته در مسیر داده", "#55 · نگار موسوی · ۱ هفته پیش · ۱ نظر", ["bug"])],
        "pulls": [("content(path): add product starter", "#70 · الهام صادقی · ۳ روز پیش · +۳۱۰ −۱۲", ["ready for review"]), ("fix(links): update data path resources", "#66 · حسین رضایی · ۶ روز پیش · +۸ −۸", ["approved"])],
    },
    {
        "slug": "rasad", "name": "رصد", "owner": "devtalks / rasad",
        "license": "Apache-2.0", "status": "در حال توسعه", "statusClass": "accent", "icon": "activity",
        "category": "infra", "tags": ["dashboard", "transparency", "python", "community"],
        "description": "داشبورد شفافیت جامعه؛ نشان می‌دهد پروژه‌ها چطور پیش می‌روند و هر کسی کجای کار ایستاده است.",
        "long": "رصد یک داشبورد سبک برای پیگیری سلامت پروژه‌های جامعه است: آخرین فعالیت، ایشوهای باز، وضعیت انتشار و سهم همکاران. هدف، شفافیت بیشتر و کمک به تیم‌ها برای دیدن نقاطی است که به کمک نیاز دارند.",
        "impact": "شفافیت برای ۳۸ پروژهٔ جامعه",
        "stars": 320, "forks": 24, "watches": 12, "issuesCount": 6, "pullsCount": 1,
        "updated": "۱ هفته پیش", "language": "Python", "languageDot": "py",
        "langs": [("Python", 62, "py"), ("TypeScript", 30, "ts"), ("CSS", 8, "css")],
        "team": 5, "website": "rasad.devtalks.ir", "websiteLabel": "rasad.devtalks.ir",
        "why": "وقتی جامعه چند پروژهٔ موازی دارد، فهم وضعیت هر پروژه سخت می‌شود. رصد این تصویر را در یک داشبورد ساده جمع می‌کند تا همه بدانند کجا کمک لازم است.",
        "features": ["نمای سلامت پروژه‌ها در یک نگاه", "نمودار فعالیت و مشارکت‌کننده‌ها", "هشدار برای پروژه‌های کم‌فعالیت", "خروجی عمومی برای گزارش جامعه"],
        "stack": ["Python", "FastAPI", "SQLite", "Chart.js"],
        "contrib": "این پروژه در مرحلهٔ آزمایشی است و برای طراحی داشبورد، پایتون و مستندسازی کمک می‌خواهد. ایده‌های تازه هم خوش‌آمدند.",
        "files": [("app/", "feat(health): stale project score", "۱ هفته پیش"), ("templates/", "feat(dashboard): project cards", "۲ هفته پیش"), ("scripts/", "chore: sync community repos", "۳ هفته پیش"), ("README.md", "docs: data sources", "۲ هفته پیش"), ("requirements.txt", "chore: pin fastapi", "۱ ماه پیش"), ("LICENSE", "chore: Apache-2.0", "۱ سال پیش")],
        "releases": [("v0.4.0", "Project health cards", "۲ هفته پیش", "کارت‌های سلامت پروژه و امتیاز فعالیت."), ("v0.3.0", "Community overview", "۲ ماه پیش", "نمای کلی پروژه‌ها و همکاران.")],
        "issues": [("افزودن فیلتر بر اساس حوزهٔ پروژه", "#42 · پویا نیک‌پور · ۳ روز پیش · ۲ نظر", ["enhancement"]), ("نمایش آخرین کامیت هر پروژه", "#38 · امیرحسین کریمی · ۶ روز پیش · ۳ نظر", ["good first issue"]), ("مستندسازی منابع داده", "#33 · مریم رستمی · ۲ هفته پیش · ۱ نظر", ["docs"])],
        "pulls": [("feat(ui): project health cards", "#46 · سارا احمدی · ۴ روز پیش · +۱۶۰ −۲۴", ["ready for review"])],
    },
]

PROJECT_BY_SLUG = {project["slug"]: project for project in PROJECTS}


def project_readme(project: dict) -> str:
    features = "".join(f"<li>{item}</li>" for item in project["features"])
    stack = "".join(f'<span class="tag plain">{item}</span>' for item in project["stack"])
    return f'''
      <h2 style="font-size:30px;font-weight:800;color:var(--text);margin:0 0 4px">{project["name"]}</h2>
      <p style="font-size:14px;color:var(--muted);margin-top:0">{project["description"]}</p>
      <p>{project["long"]}</p>
      <blockquote>«{project["impact"]}»</blockquote>
      <h2 id="why"><span class="h">##</span>چرا این پروژه؟</h2>
      <p>{project["why"]}</p>
      <h2 id="features"><span class="h">##</span>چه کاری انجام می‌دهد؟</h2>
      <ul>{features}</ul>
      <h2 id="stack"><span class="h">##</span>ابزارها و فناوری‌ها</h2>
      <div class="chips">{stack}</div>
      <h2 id="contribute"><span class="h">##</span>چطور مشارکت کنم؟</h2>
      <p>{project["contrib"]}</p>
      <ol>
        <li>یک ایشوی <code>good first issue</code> انتخاب کن.</li>
        <li>مخزن را فورک کن و یک برنچ با نام توصیفی بساز.</li>
        <li>تغییر کوچک را با تست و توضیح بفرست؛ بازخورد حداکثر ۴۸ ساعت طول می‌کشد.</li>
      </ol>
      <p>برای گفت‌وگو دربارهٔ پروژه، از صفحهٔ <a href="{BASE}events.html">رویدادها</a> یا <a href="{BASE}members.html">اعضای جامعه</a> شروع کن.</p>
      <h2 id="license"><span class="h">##</span>مجوز</h2>
      <p>{project["license"]} © ۱۴۰۵ DevTalks Community. استفادهٔ آزاد با نگه‌داشتن نام و مجوز.</p>'''


def project_page(project: dict) -> str:
    slug = project["slug"]
    files_html = "".join(
        f'''<div class="file-row"><div class="file-name"><i data-icon="file"></i><span>{name}</span></div><div class="file-commit">{commit}</div><div class="file-date">{date}</div></div>'''
        for name, commit, date in project["files"]
    )
    langbar = "".join(
        f'<span style="width:{pct}%;background:{"var(--muted)" if dot == "other" else "var(--c-" + dot + ")"};border-radius:99px"></span>'
        for _, pct, dot in project["langs"]
    )
    lang_meta = "".join(
        f'<span class="item"><i class="lang-dot dot-{dot}"></i> {label} {to_fa(pct)}٪</span>'
        for label, pct, dot in project["langs"]
    )
    tags = "".join(f'<span class="tag plain">{tag}</span>' for tag in project["tags"])
    releases_html = "".join(
        f'''<div class="release-item"><span class="tag {("green" if i == 0 else "")}">{version}</span><div><b>{title}</b><span>{date} · {desc}</span></div></div>'''
        for i, (version, title, date, desc) in enumerate(project["releases"])
    )
    release_cards = "".join(
        f'''<div class="card" style="padding:14px;margin-bottom:10px">
              <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap"><span class="tag {("green" if i == 0 else "")}">{version}</span><b style="font-size:13px">{title}</b><span class="badge" style="margin-inline-start:auto">{date}</span></div>
              <p style="font-size:11px;color:var(--muted);line-height:1.9;margin-top:6px">{desc}</p>
            </div>''' for i, (version, title, date, desc) in enumerate(project["releases"])
    )
    issues_html = "".join(
        f'''<div class="issue-row"><i data-icon="circle-dot"></i><div><a class="issue-title" href="#">{title}</a><div class="issue-meta">{meta}</div></div><div class="issue-labels">{''.join(f'<span class="tag plain">{label}</span>' for label in labels)}</div></div>'''
        for title, meta, labels in project["issues"]
    )
    pulls_html = "".join(
        f'''<div class="issue-row"><i data-icon="git-pull-request" style="color:var(--green)"></i><div><a class="issue-title" href="#">{title}</a><div class="issue-meta">{meta}</div></div><div class="issue-labels">{''.join(f'<span class="tag plain">{label}</span>' for label in labels)}</div></div>'''
        for title, meta, labels in project["pulls"]
    )
    contributor_colors = [("#2f81f7", "#a371f7", "س"), ("#f778ba", "#d29922", "ن"), ("#1f9d8f", "#3fb950", "ا"), ("#6366f1", "#06b6d4", "م"), ("#e85d4a", "#f59e0b", "ع"), ("#8b5cf6", "#06b6d4", "ر")]
    contributors = "".join(
        f'<span class="av" style="--a1:{a1};--a2:{a2}">{initial}</span>' for a1, a2, initial in contributor_colors
    )
    icon_class = {"product": "", "data": "purple", "infra": "green", "education": "orange"}.get(project["category"], "")
    repo_icon = f'<div class="repo-ic {icon_class}"><i data-icon="{project["icon"]}"></i></div>'
    canonical = f"{SITE}/projects/{slug}.html"
    status_class = project["statusClass"]

    content = f'''
<div class="content-crumb">
  <a href="{BASE}projects.html"><i data-icon="arrow-right" class="icon-xs"></i> پروژه‌ها</a>
  <span class="sep">/</span><span class="current">{project["name"]}</span>
</div>

<div data-tabs>
  <div class="repo-page-head">
    <div class="repo-title-row">
      {repo_icon}
      <h1><span class="owner">devtalks</span><span class="sep">/</span>{slug}</h1>
      <span class="badge" style="font-family:var(--font-mono);font-size:8.5px">Public</span>
      <div class="repo-actions-row">
        <button class="btn sm" data-site-toast="دکمهٔ ستاره در نسخهٔ عمومی نمایشی است."><i data-icon="star" class="icon-sm"></i> Star <b class="mono">{to_fa(project["stars"])}</b></button>
        <button class="btn sm" data-site-toast="لینک فورک در نسخهٔ نمایشی است."><i data-icon="git-fork" class="icon-sm"></i> Fork <b class="mono">{to_fa(project["forks"])}</b></button>
        <button class="btn sm ghost" data-site-toast="یادآوری فعالیت‌ها فعال شد."><i data-icon="eye" class="icon-sm"></i> Watch <b class="mono">{to_fa(project["watches"])}</b></button>
        <a class="btn sm ghost" href="{BASE}login.html" data-auth-gate data-next="app/project.html">مشارکت در برنامه <i data-icon="arrow-left" class="icon-sm"></i></a>
      </div>
    </div>
    <div class="repo-sub">
      <span class="badge">{project["license"]}</span>
      <span class="item"><i data-icon="star" class="icon-xs"></i> {to_fa(project["stars"])} ستاره</span>
      <span class="item"><i data-icon="git-fork" class="icon-xs"></i> {to_fa(project["forks"])} فورک</span>
      <span class="item"><i data-icon="alert-circle" class="icon-xs"></i> {to_fa(project["issuesCount"])} ایشوی باز</span>
      <span class="item"><i data-icon="git-commit" class="icon-xs"></i> آخرین کامیت: {project["updated"]}</span>
      <span class="badge {status_class}">{project["status"]}</span>
    </div>
    <div class="repo-tabs" role="tablist" aria-label="بخش‌های پروژه">
      <button class="rtab active" data-tab="code" role="tab" aria-selected="true"><i data-icon="code" class="icon-sm"></i> Code</button>
      <button class="rtab" data-tab="issues" role="tab" aria-selected="false"><i data-icon="alert-circle" class="icon-sm"></i> Issues <span class="num">{to_fa(project["issuesCount"])}</span></button>
      <button class="rtab" data-tab="pulls" role="tab" aria-selected="false"><i data-icon="git-pull-request" class="icon-sm"></i> Pull requests <span class="num">{to_fa(project["pullsCount"])}</span></button>
      <button class="rtab" data-tab="releases" role="tab" aria-selected="false"><i data-icon="tag" class="icon-sm"></i> Releases <span class="num">{to_fa(len(project["releases"]))}</span></button>
    </div>
  </div>

  <div class="tab-panel" data-panel="code" style="padding-top:0">
    <div class="repo-layout">
      <div>
        <div class="code-toolbar">
          <button class="branch-btn"><i data-icon="git-branch" class="icon-sm"></i> main <i data-icon="chevron-down" class="icon-xs"></i></button>
          <span style="font-family:var(--font-mono);font-size:10px;color:var(--muted)"><b style="color:var(--text-2);font-weight:500">{slug}</b> / {project["language"]}</span>
          <div class="clone-box">
            <span class="url">git@github.com:devtalks/{slug}.git</span>
            <button class="icon-btn" data-copy="git@github.com:devtalks/{slug}.git" aria-label="کپی آدرس کلون"><i data-icon="copy" class="icon-sm"></i></button>
          </div>
        </div>

        <div class="file-table">
          <div class="file-table-head"><span><b style="color:var(--text-2)">devtalks</b> آخرین تغییر در شاخهٔ main</span><span class="commit"><i data-icon="git-commit" class="icon-xs"></i> {project["updated"]}</span></div>
          {files_html}
        </div>

        <div class="readme" id="readme">
          <div class="readme-head"><i data-icon="book-open" class="icon-sm"></i> README.md <span class="end badge green"><span class="dot"></span> {project["status"]}</span></div>
          <div class="prose" style="font-size:13px;line-height:2">{project_readme(project)}</div>
        </div>
      </div>

      <aside class="repo-side">
        <section class="panel about-side">
          <div class="panel-head"><i data-icon="info"></i> دربارهٔ پروژه</div>
          <div class="panel-body">
            <p>{project["description"]}</p>
            <div class="fact-list">
              <div class="fact"><i data-icon="globe"></i> <a href="https://{project["website"]}" target="_blank" rel="noopener">{project["websiteLabel"]}</a></div>
              <div class="fact"><i data-icon="shield"></i> {project["license"]}</div>
              <div class="fact"><i data-icon="star"></i> {to_fa(project["stars"])} ستاره</div>
              <div class="fact"><i data-icon="eye"></i> {to_fa(project["watches"])} watch</div>
              <div class="fact"><i data-icon="users"></i> {to_fa(project["team"])} همکار</div>
            </div>
            <div class="chips" style="margin-top:10px">{tags}</div>
            <div class="divider"></div>
            <div class="progress" style="display:flex;overflow:hidden;background:transparent;gap:2px;height:8px">{langbar}</div>
            <div class="meta-row" style="margin-top:6px;font-size:9px">{lang_meta}</div>
          </div>
        </section>

        <section class="panel">
          <div class="panel-head"><i data-icon="tag"></i> Releases <span class="end"><span class="section-link" style="font-size:9.5px;cursor:default">همه</span></span></div>
          <div class="panel-body" style="padding-block:8px">{releases_html}</div>
        </section>

        <section class="panel">
          <div class="panel-head"><i data-icon="users"></i> Contributors <span class="end badge">{to_fa(project["team"])}</span></div>
          <div class="panel-body">
            <div class="avatars-lg" style="padding-inline-start:8px;flex-wrap:wrap;gap:5px">{contributors}</div>
            <a class="btn block sm" style="margin-top:12px" href="{BASE}login.html" data-auth-gate data-next="app/project.html"><i data-icon="plus" class="icon-sm"></i> مشارکت در برنامه</a>
            <div class="resume-print-note">مشاهدهٔ جزئیات پروژه برای همه آزاد است؛ مشارکت از داخل برنامه انجام می‌شود.</div>
          </div>
        </section>

        <div class="public-gate" style="display:block;padding:16px">
          <span class="icon-tile" style="margin-bottom:8px"><i data-icon="git-pull-request"></i></span>
          <div class="gate-copy"><b>{to_fa(project["pullsCount"])} pull request در انتظار ریویو</b><p>برای ریویو و مشارکت، از طریق برنامه وارد شو.</p></div>
        </div>
      </aside>
    </div>
  </div>

  <div class="tab-panel" data-panel="issues" hidden style="padding-top:0">
    <div class="panel" style="margin-top:12px">
      <div class="panel-head"><i data-icon="alert-circle"></i> Issues <span class="end badge">{to_fa(project["issuesCount"])} باز</span></div>
      <div class="panel-body" style="padding:0">{issues_html}</div>
    </div>
  </div>

  <div class="tab-panel" data-panel="pulls" hidden style="padding-top:0">
    <div class="panel" style="margin-top:12px">
      <div class="panel-head"><i data-icon="git-pull-request"></i> Pull requests <span class="end badge">{to_fa(project["pullsCount"])} باز</span></div>
      <div class="panel-body" style="padding:0">{pulls_html}</div>
    </div>
  </div>

  <div class="tab-panel" data-panel="releases" id="releases-tab" hidden style="padding-top:0">
    <div class="panel" style="margin-top:12px">
      <div class="panel-head"><i data-icon="tag"></i> Releases</div>
      <div class="panel-body">{release_cards}</div>
    </div>
  </div>
</div>'''

    jsonld = {
        "@context": "https://schema.org",
        "@type": "SoftwareSourceCode",
        "name": project["name"],
        "description": project["description"],
        "codeRepository": f"https://github.com/devtalks/{slug}",
        "programmingLanguage": project["language"],
        "license": project["license"],
        "url": canonical,
        "author": {"@type": "Organization", "name": "DevTalks"},
    }
    return page(f"پروژهٔ {project['name']}", project["description"], canonical, "projects", content, jsonld, "website")


# ---------------------------------------------------------------------------
# Members
# ---------------------------------------------------------------------------

MEMBERS = [
    {
        "slug": "sara-ahmadi", "name": "سارا احمدی", "english": "Sara Ahmadi", "handle": "@saraahmadi",
        "role": "طراح تجربهٔ کاربری", "company": "دیجی‌کالا", "location": "تهران، ایران",
        "since": "مهر ۱۳۹۹", "initial": "س", "a1": "#2f81f7", "a2": "#a371f7",
        "badge": "عضو هیئت‌مدیره", "status": "آمادهٔ همکاری", "email": "sara@devtalks.ir",
        "website": "sara.dev", "github": "saraahmadi", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "شش سال است که در مرز <strong>طراحی و کد</strong> کار می‌کنم؛ از دیزاین سیستم و توکن‌های رنگ تا بهینه‌سازی رندر و دسترس‌پذیری. باور دارم محصول فارسی بدون درک درست از <strong>RTL، تایپوگرافی و رفتار کاربر</strong> ساخته نمی‌شود.",
        "quote": "سارا از آن آدم‌هایی است که جزئیات را می‌بیند و بعد کاری می‌کند که بقیه هم ببینند. دیزاین سیستم بدون او فقط یک پوشهٔ کامپوننت بود.",
        "quoteBy": "امیرحسین کریمی · همکار در تاش",
        "skills": [("React / Next.js", 95), ("TypeScript", 92), ("CSS / Design Systems", 88), ("Accessibility", 86), ("Testing", 80)],
        "experience": [
            ("مهندس ارشد فرانت‌اند", "دیجی‌کالا · تیم تجربهٔ خرید", "۱۴۰۱ — اکنون", ["بازطراحی دیزاین سیستم داخلی و مهاجرت تدریجی ۴۰ تیم به آن.", "بهبود دسترس‌پذیری و سرعت صفحات محصول با تمرکز بر RTL."]),
            ("مهندس فرانت‌اند", "اسنپ · پنل رانندگان", "۱۳۹۹ — ۱۴۰۱", ["ساخت رابط‌های پیچیده برای پنل رانندگان.", "همکاری نزدیک با تیم طراحی برای ساخت اولین نسخهٔ دیزاین سیستم."]),
        ],
        "education": [("کارشناسی مهندسی کامپیوتر", "دانشگاه تهران", "۱۳۹۴ — ۱۳۹۸", "تمرکز روی تعامل انسان و کامپیوتر و طراحی رابط کاربری.")],
        "projects": [("تاش", "devtalks / taash", "دیزاین سیستم راست‌چین و دسترس‌پذیر؛ نگهدارندهٔ اصلی از نسخهٔ ۱.", "ts", 2140), ("پرسمان", "devtalks / porseman", "رابط وب جستجوی معنایی اسناد فارسی؛ طراحی تجربهٔ پاسخ و منابع.", "py", 980)],
        "badges": ["نگهدارندهٔ تاش", "منتور فرانت‌اند", "۵× سخنران", "۲۲ رویداد"],
        "availability": "پاسخ معمولاً زیر ۲۴ ساعت",
        "description": "رزومهٔ سارا احمدی، طراح تجربهٔ کاربری و نگهدارندهٔ پروژهٔ تاش در جامعهٔ DevTalks؛ مهارت‌ها، تجربه و پروژه‌ها.",
    },
    {
        "slug": "amirhossein-karimi", "name": "امیرحسین کریمی", "english": "Amirhossein Karimi", "handle": "@amirkarimi",
        "role": "مهندس نرم‌افزار", "company": "اسنپ", "location": "اصفهان، ایران",
        "since": "دی ۱۳۹۸", "initial": "ا", "a1": "#1f9d8f", "a2": "#3fb950",
        "badge": "عضو قدیمی", "status": "آمادهٔ همکاری", "email": "amir@devtalks.ir",
        "website": "amirkarimi.dev", "github": "amirkarimi", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "روی <strong>سیستم‌های توزیع‌شده</strong> و بک‌اند کار می‌کنم. دوست دارم چیزهایی بسازم که زیر بار زیاد پایدار بمانند و وقتی همه‌چیز شلوغ می‌شود، از کار نیفتند.",
        "quote": "امیرحسین همیشه اول سؤال می‌پرسد و بعد کد می‌زند. همین باعث می‌شود راه‌حل‌هایش ساده‌تر و قابل‌اعتمادتر باشند.",
        "quoteBy": "سارا احمدی · همکار در پروژهٔ مدار",
        "skills": [("Go", 94), ("PostgreSQL", 90), ("Distributed Systems", 88), ("Kafka", 82), ("Observability", 78)],
        "experience": [
            ("مهندس ارشد بک‌اند", "اسنپ · تیم پرداخت", "۱۴۰۰ — اکنون", ["طراحی و نگهداری سرویس‌های پرداخت با ترافیک بالا.", "کاهش تأخیر p99 با بازطراحی مسیرهای داغ."]),
            ("مهندس نرم‌افزار", "همراه اول · سرویس‌های داده", "۱۳۹۸ — ۱۴۰۰", ["ساخت APIهای داخلی و پایپ‌لاین‌های داده."]),
        ],
        "education": [("کارشناسی مهندسی کامپیوتر", "دانشگاه صنعتی اصفهان", "۱۳۹۳ — ۱۳۹۷", "علاقهٔ اصلی: سیستم‌های توزیع‌شده و پایگاه داده.")],
        "projects": [("مدار", "devtalks / madar", "پلتفرم رویدادهای جامعه؛ ثبت‌نام، بلیت و پخش آنلاین.", "go", 890), ("نجوا", "devtalks / najva", "کلاینت HTTP ترمینالی برای workflow روزمره.", "go", 1420)],
        "badges": ["نگهدارندهٔ مدار", "۱۲ رویداد", "منتور بک‌اند", "۳× سخنران"],
        "availability": "پاسخ معمولاً زیر ۴۸ ساعت",
        "description": "رزومهٔ امیرحسین کریمی، مهندس نرم‌افزار و فعال پروژه‌های متن‌باز جامعهٔ DevTalks؛ تجربه، مهارت‌ها و پروژه‌ها.",
    },
    {
        "slug": "negar-mousavi", "name": "نگار موسوی", "english": "Negar Mousavi", "handle": "@negarm",
        "role": "پژوهشگر داده", "company": "مستقل", "location": "تهران، ایران",
        "since": "فروردین ۱۴۰۰", "initial": "ن", "a1": "#f778ba", "a2": "#d29922",
        "badge": "پژوهشگر", "status": "در حال پژوهش", "email": "negar@devtalks.ir",
        "website": "negar.works", "github": "negarm", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "از داده‌ها <strong>داستان و تصمیم</strong> می‌سازم. علاقهٔ خاصی به زبان فارسی و ابزارهایی دارم که فارسی را بهتر می‌فهمند؛ از جستجوی معنایی تا ارزیابی پاسخ.",
        "quote": "نگار سؤال‌هایی می‌پرسد که بقیه به آن فکر نکرده‌اند. برای یک پروژهٔ داده، همین سؤال‌ها ارزشمندترین بخش کار است.",
        "quoteBy": "پویا نیک‌پور · همکار پژوهشی",
        "skills": [("Python", 93), ("PyTorch", 87), ("RAG / NLP", 90), ("Data Visualization", 80), ("Evaluation", 84)],
        "experience": [
            ("پژوهشگر ارشد داده", "مستقل · پروژه‌های زبان فارسی", "۱۴۰۱ — اکنون", ["طراحی پایپ‌لاین RAG فارسی و ارزیابی کیفیت پاسخ.", "همکاری با تیم پرسمان برای بهبود جستجوی معنایی."]),
            ("تحلیلگر داده", "دیجی‌کالا · تیم محصول", "۱۴۰۰ — ۱۴۰۱", ["ساخت داشبوردهای تصمیم‌گیری و تحلیل رفتار کاربر."]),
        ],
        "education": [("کارشناسی ارشد هوش مصنوعی", "دانشگاه صنعتی شریف", "۱۳۹۶ — ۱۳۹۸", "تمرکز روی پردازش زبان طبیعی و ارزیابی مدل‌ها.")],
        "projects": [("پرسمان", "devtalks / porseman", "پایپ‌لاین RAG برای اسناد فارسی؛ جستجو، پاسخ و استناد.", "py", 980), ("کاروان", "devtalks / karavan", "مسیرهای یادگیری برای تازه‌کارها؛ محتوای فارسی و قدم‌های عملی.", "md", 430)],
        "badges": ["پژوهشگر پرسمان", "نویسندهٔ ۳ مقاله", "منتور داده", "۸ رویداد"],
        "availability": "پاسخ معمولاً زیر ۲۴ ساعت",
        "description": "رزومهٔ نگار موسوی، پژوهشگر داده و همکار پروژهٔ پرسمان در DevTalks؛ مهارت‌ها، تجربه و پروژه‌های زبان فارسی.",
    },
    {
        "slug": "reza-sharifi", "name": "رضا شریفی", "english": "Reza Sharifi", "handle": "@rezash",
        "role": "توسعه‌دهندهٔ موبایل", "company": "کافه‌بازار", "location": "شیراز، ایران",
        "since": "اردیبهشت ۱۴۰۱", "initial": "ر", "a1": "#8b5cf6", "a2": "#06b6d4",
        "badge": "عضو فعال", "status": "آمادهٔ همکاری", "email": "reza@devtalks.ir",
        "website": "reza.dev", "github": "rezash", "languages": "فارسی (بومی) · انگلیسی (متوسط)",
        "bio": "اپلیکیشن‌هایی می‌سازم که هر روز در جیب میلیون‌ها نفر هستند. دوست دارم از <strong>ایده تا انتشار</strong> کنار تیم بمانم و تجربهٔ کاربر را ساده نگه دارم.",
        "quote": "رضا از آن آدم‌هایی است که وقتی می‌گوید «من انجامش می‌دهم»، واقعاً انجامش می‌دهد. اولین مشارکتش هم همین‌طور شروع شد.",
        "quoteBy": "مریم رستمی · مدیر جامعه",
        "skills": [("Kotlin", 92), ("Jetpack Compose", 88), ("Android", 94), ("UX Mobile", 78), ("Testing", 75)],
        "experience": [
            ("توسعه‌دهندهٔ ارشد اندروید", "کافه‌بازار · تیم تجربه", "۱۴۰۲ — اکنون", ["بازنویسی بخشی از اپ با Compose و بهبود عملکرد."]),
            ("توسعه‌دهندهٔ اندروید", "استارتاپ همسفر", "۱۴۰۱ — ۱۴۰۲", ["ساخت اولین نسخهٔ اپ و انتشار در بازار."]),
        ],
        "education": [("کارشناسی مهندسی نرم‌افزار", "دانشگاه شیراز", "۱۳۹۵ — ۱۳۹۹", "پروژهٔ پایانی: اپلیکیشن مسیریابی دوچرخه.")],
        "projects": [("تاش", "devtalks / taash", "همکاری در نسخهٔ موبایل دیزاین سیستم و کامپوننت‌های Compose.", "ts", 2140), ("مدار", "devtalks / madar", "اپ موبایل رویدادها و بلیت.", "kotlin", 670)],
        "badges": ["۸ رویداد", "نویسندهٔ ۲ مقاله", "همکار تاش", "عضو فعال"],
        "availability": "پاسخ معمولاً زیر ۷۲ ساعت",
        "description": "رزومهٔ رضا شریفی، توسعه‌دهندهٔ موبایل و عضو فعال جامعهٔ DevTalks؛ تجربه، مهارت‌ها و پروژه‌ها.",
    },
    {
        "slug": "maryam-rostami", "name": "مریم رستمی", "english": "Maryam Rostami", "handle": "@maryamr",
        "role": "مدیر جامعه", "company": "DevTalks", "location": "مشهد، ایران",
        "since": "خرداد ۱۳۹۹", "initial": "م", "a1": "#0e7490", "a2": "#3fb950",
        "badge": "مدیر جامعه", "status": "در حال برنامه‌ریزی رویداد", "email": "maryam@devtalks.ir",
        "website": "devtalks.ir", "github": "maryamr", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "فضایی امن و صمیمی برای آدم‌ها می‌سازم؛ کسی که یادش می‌ماند چه کسی تازه آمده و چه کسی کمک می‌خواهد. بخش زیادی از کارم <strong>گوش دادن</strong> است.",
        "quote": "مریم پشت صحنهٔ خیلی از رویدادهاست. اگر جایی احساس کردی کسی حواسش به تو نیست، احتمالاً مریم هنوز نرسیده.",
        "quoteBy": "زهرا کاظمی · همکار رویداد",
        "skills": [("Community Building", 95), ("Event Design", 92), ("Facilitation", 88), ("Writing", 80), ("Conflict Resolution", 76)],
        "experience": [
            ("مدیر جامعه", "DevTalks", "۱۴۰۰ — اکنون", ["طراحی و اجرای ۲۴ رویداد آنلاین و حضوری.", "ساختن فرایند خوش‌آمدگویی و همراهی اعضای تازه."]),
            ("هماهنگ‌کنندهٔ رویداد", "خانهٔ نوآوری", "۱۳۹۹ — ۱۴۰۰", ["هماهنگی رویدادهای فناوری و کارگاه‌های آموزشی."]),
        ],
        "education": [("کارشناسی علوم ارتباطات", "دانشگاه فردوسی مشهد", "۱۳۹۴ — ۱۳۹۸", "تمرکز روی ارتباطات سازمانی و جامعه‌محور.")],
        "projects": [("مدار", "devtalks / madar", "طراحی تجربهٔ ثبت‌نام و همراهی مهمان‌ها.", "go", 890), ("کاروان", "devtalks / karavan", "محتوای خوش‌آمدگویی و راهنمای اعضای تازه.", "md", 430)],
        "badges": ["مدیر ۲۴ رویداد", "میزبان جامعه", "منتور ارتباطات", "عضو هیئت‌مدیره"],
        "availability": "پاسخ معمولاً زیر ۲۴ ساعت",
        "description": "رزومهٔ مریم رستمی، مدیر جامعهٔ DevTalks و طراح رویدادها؛ تجربه، مهارت‌ها و فعالیت‌های جامعه.",
    },
    {
        "slug": "pooya-nikpour", "name": "پویا نیک‌پور", "english": "Pooya Nikpour", "handle": "@pooyan",
        "role": "مهندس زیرساخت", "company": "ابر آروان", "location": "تبریز، ایران",
        "since": "آبان ۱۴۰۰", "initial": "پ", "a1": "#3730a3", "a2": "#06b6d4",
        "badge": "مهندس زیرساخت", "status": "آمادهٔ همکاری", "email": "pooya@devtalks.ir",
        "website": "pooya.dev", "github": "pooyan", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "پشت صحنه همه‌چیز را روشن نگه می‌دارم؛ از سرورها و استقرار تا اینکه رویدادها بدون قطعی برگزار شوند. علاقه‌ام <strong>ابزارهای ساده</strong> و قابل‌اعتماد است.",
        "quote": "پویا اگر یک ساعت وقت داشته باشد، اول ابزارش را درست می‌کند. بعد با همان ابزار، کار یک روز را در ده دقیقه انجام می‌دهد.",
        "quoteBy": "امیرحسین کریمی · همکار زیرساخت",
        "skills": [("Linux", 93), ("Kubernetes", 88), ("Terraform", 84), ("Observability", 86), ("Security", 78)],
        "experience": [
            ("مهندس زیرساخت", "ابر آروان · پلتفرم", "۱۴۰۲ — اکنون", ["نگهداری خوشه‌های Kubernetes و بهبود مشاهده‌پذیری."]),
            ("مهندس DevOps", "استارتاپ داده‌ای", "۱۴۰۰ — ۱۴۰۲", ["ساخت CI/CD و اتوماسیون استقرار."]),
        ],
        "education": [("کارشناسی مهندسی کامپیوتر", "دانشگاه تبریز", "۱۳۹۵ — ۱۳۹۹", "علاقهٔ اصلی: شبکه و سیستم‌های عامل.")],
        "projects": [("نجوا", "devtalks / najva", "نگهداری انتشار و بسته‌بندی ابزار.", "go", 1420), ("رصد", "devtalks / rasad", "داشبورد شفافیت و پایش پروژه‌های جامعه.", "py", 320)],
        "badges": ["نگهدارندهٔ نجوا", "نویسندهٔ ۵ مقاله", "منتور زیرساخت", "۱۱ رویداد"],
        "availability": "پاسخ معمولاً زیر ۴۸ ساعت",
        "description": "رزومهٔ پویا نیک‌پور، مهندس زیرساخت و همکار پروژه‌های متن‌باز DevTalks؛ مهارت‌ها و تجربه.",
    },
    {
        "slug": "elham-sadeghi", "name": "الهام صادقی", "english": "Elham Sadeghi", "handle": "@elhams",
        "role": "مدیر محصول", "company": "فیدیبو", "location": "کرج، ایران",
        "since": "مرداد ۱۴۰۲", "initial": "ا", "a1": "#e85d4a", "a2": "#bc8cff",
        "badge": "مدیر محصول", "status": "آمادهٔ همکاری", "email": "elham@devtalks.ir",
        "website": "elham.pm", "github": "elhams", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "بین نیاز آدم‌ها و راه‌حل فنی <strong>پل</strong> می‌زنم؛ کمک می‌کنم تیم چیز درست را برای آدم درست بسازد. دوست دارم محصولی بسازیم که واقعاً استفاده شود.",
        "quote": "الهام سؤال «برای چه کسی؟» را قبل از «چطور؟» می‌پرسد. همین باعث می‌شود تیم وقتش را جای درستی خرج کند.",
        "quoteBy": "سارا احمدی · همکار محصول",
        "skills": [("Product Strategy", 92), ("User Research", 88), ("Roadmapping", 90), ("Analytics", 78), ("Facilitation", 82)],
        "experience": [
            ("مدیر محصول", "فیدیبو · تجربهٔ شنونده", "۱۴۰۲ — اکنون", ["توسعهٔ محصول صوتی و بهبود نرخ نگه‌داشت کاربر."]),
            ("مدیر محصول", "استارتاپ آموزشی", "۱۴۰۰ — ۱۴۰۲", ["ساخت اولین نسخهٔ محصول و همکاری با تیم فنی."]),
        ],
        "education": [("کارشناسی ارشد مدیریت کسب‌وکار", "دانشگاه تهران", "۱۳۹۷ — ۱۳۹۹", "تمرکز روی نوآوری و طراحی محصول.")],
        "projects": [("کاروان", "devtalks / karavan", "طراحی مسیر یادگیری و تجربهٔ کاربر.", "md", 430), ("مدار", "devtalks / madar", "بهبود تجربهٔ ثبت‌نام و ارتباط با مهمان.", "go", 890)],
        "badges": ["منتور محصول", "۵ پروژهٔ مشترک", "۲ مقاله", "۶ رویداد"],
        "availability": "پاسخ معمولاً زیر ۲۴ ساعت",
        "description": "رزومهٔ الهام صادقی، مدیر محصول و همکار پروژه‌های جامعهٔ DevTalks؛ تجربه، مهارت‌ها و پروژه‌ها.",
    },
    {
        "slug": "hossein-rezaei", "name": "حسین رضایی", "english": "Hossein Rezaei", "handle": "@hosseinr",
        "role": "معلم و تولیدکنندهٔ محتوا", "company": "مستقل", "location": "اصفهان، ایران",
        "since": "شهریور ۱۳۹۸", "initial": "ح", "a1": "#14b8a6", "a2": "#84cc16",
        "badge": "معلم جامعه", "status": "آمادهٔ همکاری", "email": "hossein@devtalks.ir",
        "website": "hossein.learn", "github": "hosseinr", "languages": "فارسی (بومی) · انگلیسی (پیشرفته)",
        "bio": "پیچیده‌ترین موضوع‌ها را <strong>ساده</strong> توضیح می‌دهم؛ برای کسانی که تازه شروع کرده‌اند، بهترین هم‌مسیر بودن یعنی همین. دوست دارم یادگیری بدون ترس باشد.",
        "quote": "حسین بلد است چطور یک مفهوم ترسناک را به یک قدم کوچک تبدیل کند. بعد از کلاسش آدم احساس می‌کند «این هم شد که چیزی نیست».",
        "quoteBy": "هستی رضایی · نویسندهٔ جامعه",
        "skills": [("Teaching", 95), ("Technical Writing", 90), ("JavaScript", 84), ("Content Design", 88), ("Facilitation", 82)],
        "experience": [
            ("معلم و تولیدکنندهٔ محتوا", "مستقل", "۱۳۹۹ — اکنون", ["ساخت دوره‌ها و مقاله‌های آموزشی فارسی.", "همکاری با DevTalks در تولید محتوای تازه‌کارها."]),
            ("توسعه‌دهندهٔ فرانت‌اند", "استارتاپ آموزشی", "۱۳۹۸ — ۱۳۹۹", ["ساخت رابط‌های آموزشی و مستندسازی."]),
        ],
        "education": [("کارشناسی مهندسی کامپیوتر", "دانشگاه اصفهان", "۱۳۹۳ — ۱۳۹۷", "علاقهٔ اصلی: آموزش برنامه‌نویسی.")],
        "projects": [("کاروان", "devtalks / karavan", "نوشتن مسیرهای یادگیری و محتوای فارسی.", "md", 430), ("تاش", "devtalks / taash", "مستندسازی فارسی دیزاین سیستم.", "ts", 2140)],
        "badges": ["۱۹ مقاله", "منتور آموزش", "۳× سخنران", "۱۰ رویداد"],
        "availability": "پاسخ معمولاً زیر ۲۴ ساعت",
        "description": "رزومهٔ حسین رضایی، معلم و تولیدکنندهٔ محتوای فارسی و همکار آموزشی جامعهٔ DevTalks؛ تجربه و مهارت‌ها.",
    },
    {
        "slug": "zohreh-kazemi", "name": "زهرا کاظمی", "english": "Zohreh Kazemi", "handle": "@zohrehk",
        "role": "عکاس و روایتگر رویداد", "company": "مستقل", "location": "تهران، ایران",
        "since": "دی ۱۴۰۱", "initial": "ز", "a1": "#f59e0b", "a2": "#ef4444",
        "badge": "روایتگر", "status": "آمادهٔ همکاری", "email": "zohreh@devtalks.ir",
        "website": "zohreh.photo", "github": "zohrehk", "languages": "فارسی (بومی) · انگلیسی (متوسط)",
        "bio": "لحظه‌های جامعه را ثبت می‌کنم؛ از خنده‌های بین جلسه‌ها تا تمرکز عمیق آدم‌ها روی یک مسئله. باور دارم <strong>روایت بصری</strong> بخشی از حافظهٔ جامعه است.",
        "quote": "زهرا چیزی را می‌بیند که بقیه در شلوغی رویداد از دست می‌دهند. عکس‌هایش باعث می‌شوند آدم‌ها دوباره آن روز را زندگی کنند.",
        "quoteBy": "مریم رستمی · مدیر جامعه",
        "skills": [("Photography", 94), ("Visual Storytelling", 90), ("Photo Editing", 86), ("Event Coverage", 92), ("Social Media", 78)],
        "experience": [
            ("عکاس و روایتگر رویداد", "DevTalks", "۱۴۰۲ — اکنون", ["ثبت تصویری ۱۵ رویداد جامعه.", "ساخت آرشیو تصویری و روایت‌های کوتاه."]),
            ("عکاس پروژه‌های مستقل", "مستقل", "۱۴۰۱ — اکنون", ["همکاری با تیم‌های محصول و رویداد."]),
        ],
        "education": [("کارشناسی عکاسی", "دانشگاه هنر تهران", "۱۳۹۶ — ۱۴۰۰", "تمرکز روی عکاسی مستند و روایت بصری.")],
        "projects": [("مدار", "devtalks / madar", "ثبت تصویری رویدادها و آرشیو بصری.", "go", 890), ("کاروان", "devtalks / karavan", "تصویرسازی مسیرهای یادگیری.", "md", 430)],
        "badges": ["۱۵ رویداد", "آرشیو تصویری", "روایتگر جامعه", "۳ مقاله"],
        "availability": "پاسخ معمولاً زیر ۴۸ ساعت",
        "description": "رزومهٔ زهرا کاظمی، عکاس و روایتگر رویدادهای جامعهٔ DevTalks؛ تجربه، مهارت‌ها و فعالیت‌ها.",
    },
]

MEMBER_BY_SLUG = {member["slug"]: member for member in MEMBERS}


def to_fa(value) -> str:
    digits = "۰۱۲۳۴۵۶۷۸۹"
    return str(value).translate(str.maketrans("0123456789", digits)).replace(",", "٬")


PROJECT_NAME_SLUG = {"تاش": "taash", "پرسمان": "porseman", "مدار": "madar", "نجوا": "najva", "کاروان": "karavan", "رصد": "rasad"}


def project_card(project) -> str:
    name, owner, desc, lang, stars = project
    lang_label = {"ts": "TypeScript", "py": "Python", "go": "Go", "kotlin": "Kotlin", "md": "Docs"}.get(lang, lang)
    project_slug = PROJECT_NAME_SLUG.get(name, "")
    project_href = f"{BASE}projects/{project_slug}.html" if project_slug else f"{BASE}projects.html"
    return f'''
      <article class="card repo-card">
        <div class="repo-top">
          <div class="repo-ic"><i data-icon="package"></i></div>
          <div><div class="repo-name"><a href="{project_href}">{name}</a></div><div class="repo-owner">{owner}</div></div>
        </div>
        <p class="repo-desc">{desc}</p>
        <div class="repo-meta">
          <span class="item"><i class="lang-dot dot-{lang}"></i> {lang_label}</span>
          <span class="item"><i data-icon="heart"></i> <b>{to_fa(stars)}</b></span>
        </div>
      </article>'''


def member_page(member: dict) -> str:
    slug = member["slug"]
    canonical = f"{SITE}/members/{slug}.html"
    skills_html = "".join(
        f'''<div class="skill">
              <div class="skill-top"><span>{name}</span><b>{to_fa(pct)}٪</b></div>
              <div class="progress thin"><span style="width:{pct}%"></span></div>
            </div>''' for name, pct in member["skills"]
    )
    experience_html = "".join(
        f'''<div class="tl-item"><div class="tl-card">
              <div class="tl-head"><div><div class="tl-title">{title}</div><div class="tl-org">{org}</div></div><span class="tl-date">{date}</span></div>
              <ul class="tl-body">{''.join(f'<li>{item}</li>' for item in bullets)}</ul>
            </div></div>''' for title, org, date, bullets in member["experience"]
    )
    education_html = "".join(
        f'''<article class="card edu-card">
              <span class="edu-badge"><i data-icon="graduation-cap"></i></span>
              <div><h3>{degree}</h3><div class="org">{org} · {date}</div><p>{desc}</p></div>
            </article>''' for degree, org, date, desc in member["education"]
    )
    projects_html = "".join(project_card(project) for project in member["projects"])
    badges_html = "".join(f'<span class="badge"><i data-icon="award" class="icon-xs"></i> {badge}</span>' for badge in member["badges"])
    resume_facts = f'''
        <div class="fact"><i data-icon="briefcase"></i> <b>{member["role"]}</b></div>
        <div class="fact"><i data-icon="users"></i> {member["company"]}</div>
        <div class="fact"><i data-icon="map-pin"></i> {member["location"]}</div>
        <div class="fact"><i data-icon="calendar"></i> عضو از {member["since"]}</div>
        <div class="fact"><i data-icon="mail"></i> <a href="mailto:{member["email"]}" class="mono" style="direction:ltr">{member["email"]}</a></div>
        <div class="fact"><i data-icon="github"></i> <a href="https://github.com/{member["github"]}" target="_blank" rel="noopener" class="mono" style="direction:ltr">github.com/{member["github"]}</a></div>
        <div class="fact"><i data-icon="link"></i> <a href="https://{member["website"]}" target="_blank" rel="noopener" class="mono" style="direction:ltr">{member["website"]}</a></div>
        <div class="fact"><i data-icon="globe"></i> {member["languages"]}</div>'''

    commits = [
        ("git-commit", "feat(profile): update public resume details", f"{member['role']} · ۲ روز پیش · ۳ فایل", "a1f3c9d"),
        ("git-pull-request", "fix(ui): improve RTL spacing and typography", "DevTalks · ۴ روز پیش · PR #482", "7d2e10b"),
        ("message-square", "ریویو: «چطور یک رزومهٔ روشن بنویسیم؟»", "مقالات · ۵ روز پیش", "review"),
    ]
    commits_html = "".join(
        f'''<div class="commit-row">
              <span class="commit-ico"><i data-icon="{icon}"></i></span>
              <div class="commit-main"><b>{title}</b><span>{meta}</span></div>
              <code>{code}</code>
            </div>''' for icon, title, meta, code in commits
    )
    cover_code = f'''<span class="cover-code">
          <span class="k">const</span> member = {{<br>
          &nbsp;&nbsp;name: <span class="s">'{member["english"]}'</span>,<br>
          &nbsp;&nbsp;role: <span class="s">'{member["role"]}'</span>,<br>
          &nbsp;&nbsp;since: <span class="s">'{member["since"]}'</span><br>
          }};
        </span>'''

    content = f'''
<div class="content-crumb">
  <a href="{BASE}members.html"><i data-icon="arrow-right" class="icon-xs"></i> اعضا</a>
  <span class="sep">/</span><span class="current">{esc(member["name"])}</span>
</div>

<section class="profile-hero">
  <div class="profile-cover">
    <span class="badge purple cover-badge"><i data-icon="award" class="icon-xs"></i> {member["badge"]}</span>
    {cover_code}
  </div>
  <div class="profile-main">
    <span class="avatar xl" style="--a1:{member["a1"]};--a2:{member["a2"]}">{member["initial"]}</span>
    <div class="profile-ident">
      <h1>{member["name"]} <span class="handle">{member["handle"]}</span></h1>
      <div class="role">{member["role"]} · {member["company"]} · عضو DevTalks</div>
      <div class="meta-row">
        <span class="item"><i data-icon="map-pin" class="icon-xs"></i> {member["location"]}</span>
        <span class="item"><i data-icon="calendar" class="icon-xs"></i> عضو از {member["since"]}</span>
        <span class="item"><i data-icon="globe" class="icon-xs"></i> <a href="https://{member["website"]}" target="_blank" rel="noopener">{member["website"]}</a></span>
        <span class="item"><span class="status-dot online"></span> {member["status"]}</span>
      </div>
    </div>
    <div class="profile-actions">
      <button class="btn primary" data-site-toast="برای دنبال کردن اعضا، وارد برنامه شو."><i data-icon="plus"></i> دنبال کردن</button>
      <a class="btn" href="{BASE}login.html" data-auth-gate data-next="app/member.html"><i data-icon="message-square"></i> پیام</a>
      <button class="btn ghost" data-print><i data-icon="download"></i> چاپ رزومه</button>
    </div>
  </div>
</section>

<div data-tabs>
  <div class="profile-tabs" role="tablist" aria-label="بخش‌های رزومه">
    <button class="ptab active" data-tab="overview" role="tab" aria-selected="true"><i data-icon="user"></i> نمای کلی</button>
    <button class="ptab" data-tab="experience" role="tab" aria-selected="false"><i data-icon="briefcase"></i> تجربه</button>
    <button class="ptab" data-tab="education" role="tab" aria-selected="false"><i data-icon="graduation-cap"></i> تحصیلات</button>
    <button class="ptab" data-tab="projects" role="tab" aria-selected="false"><i data-icon="package"></i> پروژه‌ها</button>
    <button class="ptab" data-tab="activity" role="tab" aria-selected="false"><i data-icon="activity"></i> فعالیت</button>
  </div>

  <div class="tab-panel" data-panel="overview">
    <div class="profile-grid">
      <div style="display:flex;flex-direction:column;gap:16px">
        <section class="panel" id="about">
          <div class="panel-head"><i data-icon="user"></i> دربارهٔ من <span class="end"><span class="badge green"><span class="dot"></span> {member["status"]}</span></span></div>
          <div class="panel-body">
            <p class="about-text">{member["bio"]}</p>
            <div class="chips" style="margin-top:12px">
              <span class="badge accent"><i data-icon="zap" class="icon-xs"></i> {member["availability"]}</span>
              <span class="badge"><i data-icon="coffee" class="icon-xs"></i> عضو جامعهٔ DevTalks</span>
            </div>
          </div>
        </section>

        <section class="panel" id="activity-heat">
          <div class="heat-panel" data-heatmap data-seed="{len(slug)}"></div>
        </section>

        <section class="panel" id="projects">
          <div class="panel-head"><i data-icon="package"></i> پروژه‌های منتخب <span class="end"><a class="section-link" href="{BASE}projects.html">همه <i data-icon="arrow-left" class="icon-xs"></i></a></span></div>
          <div class="panel-body two-col">{projects_html}</div>
        </section>

        <section class="panel" id="recent">
          <div class="panel-head"><i data-icon="git-commit"></i> فعالیت اخیر <span class="end"><span class="mono" style="font-size:9px;color:var(--muted)">last 7 days</span></span></div>
          <div class="panel-body"><div class="commit-list">{commits_html}</div></div>
        </section>
      </div>

      <aside class="profile-aside">
        <section class="panel">
          <div class="panel-head"><i data-icon="file-text"></i> کارت رزومه</div>
          <div class="panel-body">
            <div class="fact-list">{resume_facts}</div>
            <button class="btn block sm" style="margin-top:12px" data-print><i data-icon="download" class="icon-sm"></i> چاپ / ذخیرهٔ رزومه</button>
            <div class="resume-print-note">این رزومه برای همه قابل مشاهده است؛ برای ارتباط باید وارد برنامه شوی.</div>
          </div>
        </section>

        <section class="panel" id="skills">
          <div class="panel-head"><i data-icon="zap"></i> مهارت‌ها</div>
          <div class="panel-body"><div class="skills">{skills_html}</div></div>
        </section>

        <section class="panel">
          <div class="panel-head"><i data-icon="award"></i> نشان‌ها</div>
          <div class="panel-body"><div class="badge-list">{badges_html}</div></div>
        </section>

        <section class="panel quote-card">
          <i data-icon="quote" class="icon-lg"></i>
          <blockquote>«{member["quote"]}»</blockquote>
          <div class="who"><span class="avatar sm" style="--a1:{member["a1"]};--a2:{member["a2"]}">{member["initial"]}</span><div><b>{member["quoteBy"].split(" · ")[0]}</b><span>{member["quoteBy"].split(" · ")[-1]}</span></div></div>
        </section>
      </aside>
    </div>
  </div>

  <div class="tab-panel" data-panel="experience" hidden>
    <div class="profile-grid">
      <div class="panel">
        <div class="panel-head"><i data-icon="briefcase"></i> تجربهٔ حرفه‌ای</div>
        <div class="panel-body"><div class="timeline">{experience_html}</div></div>
      </div>
      <aside class="profile-aside">
        <section class="panel"><div class="panel-head"><i data-icon="file-text"></i> خلاصهٔ رزومه</div><div class="panel-body"><div class="fact-list">{resume_facts}</div></div></section>
      </aside>
    </div>
  </div>

  <div class="tab-panel" data-panel="education" hidden>
    <div class="profile-grid">
      <div class="panel"><div class="panel-head"><i data-icon="graduation-cap"></i> تحصیلات</div><div class="panel-body" style="display:flex;flex-direction:column;gap:12px">{education_html}</div></div>
      <aside class="profile-aside">
        <section class="panel"><div class="panel-head"><i data-icon="award"></i> نشان‌ها</div><div class="panel-body"><div class="badge-list">{badges_html}</div></div></section>
      </aside>
    </div>
  </div>

  <div class="tab-panel" data-panel="projects" hidden>
    <div class="panel">
      <div class="panel-head"><i data-icon="package"></i> پروژه‌های مشترک <span class="end"><a class="section-link" href="{BASE}projects.html">همهٔ پروژه‌ها <i data-icon="arrow-left" class="icon-xs"></i></a></span></div>
      <div class="panel-body grid grid-2">{projects_html}</div>
    </div>
  </div>

  <div class="tab-panel" data-panel="activity" hidden>
    <div style="display:flex;flex-direction:column;gap:16px">
      <section class="panel"><div class="heat-panel" data-heatmap data-seed="{len(slug) + 3}"></div></section>
      <section class="panel"><div class="panel-head"><i data-icon="activity"></i> فعالیت اخیر</div><div class="panel-body"><div class="commit-list">{commits_html}</div></div></section>
    </div>
  </div>
</div>'''

    jsonld = {
        "@context": "https://schema.org",
        "@type": "Person",
        "name": member["name"],
        "jobTitle": member["role"],
        "worksFor": {"@type": "Organization", "name": member["company"]},
        "address": {"@type": "PostalAddress", "addressLocality": member["location"], "addressCountry": "IR"},
        "url": canonical,
        "description": member["description"],
        "sameAs": [f"https://github.com/{member['github']}", f"https://{member['website']}"],
    }
    return page(f"رزومهٔ {member['name']}", member["description"], canonical, "members", content, jsonld, "profile")


# ---------------------------------------------------------------------------
# Build
# ---------------------------------------------------------------------------

ALL_ARTICLES = json.loads((ROOT / "scripts" / "articles-data.json").read_text())
for key in ARTICLE_ORDER:
    ALL_ARTICLES[key]["slug"] = ALL_ARTICLES[key]["slug"]


def build() -> None:
    (ROOT / "articles").mkdir(exist_ok=True)
    (ROOT / "events").mkdir(exist_ok=True)
    (ROOT / "members").mkdir(exist_ok=True)
    (ROOT / "projects").mkdir(exist_ok=True)

    for project in PROJECTS:
        out = ROOT / "projects" / f"{project['slug']}.html"
        out.write_text(project_page(project), encoding="utf-8")
        print("project", out.relative_to(ROOT))

    for index, key in enumerate(ARTICLE_ORDER):
        data = ALL_ARTICLES[key]
        out = ROOT / "articles" / f"{data['slug']}.html"
        out.write_text(article_page(key, data, index), encoding="utf-8")
        print("article", out.relative_to(ROOT))

    for event in EVENTS:
        out = ROOT / "events" / f"{event['slug']}.html"
        out.write_text(event_page(event), encoding="utf-8")
        print("event", out.relative_to(ROOT))

    for member in MEMBERS:
        out = ROOT / "members" / f"{member['slug']}.html"
        out.write_text(member_page(member), encoding="utf-8")
        print("member", out.relative_to(ROOT))

    write_sitemap()


def write_sitemap() -> None:
    urls = [
        ("", "1.0"),
        ("events.html", "0.9"),
        ("members.html", "0.9"),
        ("projects.html", "0.8"),
        ("articles.html", "0.9"),
    ]
    urls += [(f"events/{e['slug']}.html", "0.7") for e in EVENTS]
    urls += [(f"members/{m['slug']}.html", "0.6") for m in MEMBERS]
    urls += [(f"articles/{a['slug']}.html", "0.7") for a in ALL_ARTICLES.values()]
    urls += [(f"projects/{p['slug']}.html", "0.7") for p in PROJECTS]
    items = "".join(
        f"  <url><loc>{SITE}/{path}</loc><changefreq>monthly</changefreq><priority>{priority}</priority></url>\n"
        for path, priority in urls
    )
    sitemap = (
        '<?xml version="1.0" encoding="UTF-8"?>\n'
        '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
        f"{items}</urlset>\n"
    )
    (ROOT / "sitemap.xml").write_text(sitemap, encoding="utf-8")
    (ROOT / "robots.txt").write_text(
        "User-agent: *\nAllow: /\nDisallow: /app/\nDisallow: /app\nDisallow: /login.html\nDisallow: /signup.html\n\n"
        f"Sitemap: {SITE}/sitemap.xml\n",
        encoding="utf-8",
    )
    print("sitemap.xml, robots.txt")


if __name__ == "__main__":
    build()

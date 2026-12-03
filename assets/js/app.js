/* DevTalks — application shell & interactions */
(function () {
  "use strict";

  const D = document;
  const $ = (s, r) => (r || D).querySelector(s);
  const $$ = (s, r) => Array.from((r || D).querySelectorAll(s));
  const ic = (n, c) => (window.DT ? window.DT.icon(n, c) : "");
  const fileIc = (n) => (window.DT ? window.DT.fileIcon(n) : "");
  const page = D.body.getAttribute("data-page") || "index";

  const FA_DIGITS = ["۰", "۱", "۲", "۳", "۴", "۵", "۶", "۷", "۸", "۹"];
  const toFa = (v) => String(v).replace(/\d/g, (d) => FA_DIGITS[+d]).replace(/,/g, "٬");
  const toEnDigits = (v) => String(v).replace(/[۰-۹]/g, (d) => String("۰۱۲۳۴۵۶۷۸۹".indexOf(d))).replace(/[٠-٩]/g, (d) => String("٠١٢٣٤٥٦٧٨٩".indexOf(d)));

  const PAGES = {
    index: { file: "index.html", tab: "خانه", tabFile: "index.html", group: "community", groupLabel: "community", tree: "index.html", outline: true },
    members: { file: "members.html", tab: "اعضا", tabFile: "members.html", group: "community", groupLabel: "community", tree: "members.html", outline: true },
    member: { file: "member.html", tab: "پروفایل", tabFile: "sara-ahmadi.md", group: "community", groupLabel: "members", tree: "sara-ahmadi.md" },
    join: { file: "join.html", tab: "عضویت", tabFile: "join.md", group: "community", groupLabel: "community", tree: "join.md", outline: true },
    events: { file: "events.html", tab: "رویدادها", tabFile: "events.html", group: "events", groupLabel: "events", tree: "events.html", outline: true },
    event: { file: "event.html", tab: "رویداد #۲۴", tabFile: "devtalks-24.md", group: "events", groupLabel: "events", tree: "devtalks-24.md" },
    projects: { file: "projects.html", tab: "پروژه‌ها", tabFile: "projects.html", group: "projects", groupLabel: "projects", tree: "projects.html", outline: true },
    project: { file: "project.html", tab: "تاش", tabFile: "taash.md", group: "projects", groupLabel: "projects", tree: "taash.md" },
    articles: { file: "articles.html", tab: "مقالات", tabFile: "articles.html", group: "articles", groupLabel: "articles", tree: "articles.html", outline: true },
    article: { file: "article.html", tab: "Rust", tabFile: "why-rust.md", group: "articles", groupLabel: "articles", tree: "why-rust.md" }
  };
  const current = PAGES[page] || PAGES.index;

  /* ------------------------------------------------------------------ */
  /* Theme                                                              */
  /* ------------------------------------------------------------------ */
  const THEMES = ["dark", "light"];
  function currentTheme() {
    const t = D.documentElement.getAttribute("data-theme");
    return THEMES.includes(t) ? t : "dark";
  }
  function applyTheme(t, announce) {
    D.documentElement.setAttribute("data-theme", t);
    try { localStorage.setItem("dt-theme", t); } catch (e) { }
    const meta = $('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", t === "dark" ? "#090d13" : "#f3f6fa");
    renderThemeButtons();
    if (announce) toast(t === "dark" ? "تم تاریک فعال شد" : "تم روشن فعال شد", "sun");
  }
  function renderThemeButtons() {
    const dark = currentTheme() === "dark";
    $$("[data-theme-toggle]").forEach((btn) => {
      const next = dark ? "روشن" : "تاریک";
      btn.setAttribute("aria-label", "تغییر به تم " + next);
      btn.setAttribute("title", "تغییر به تم " + next);
      if (btn.classList.contains("status-item")) {
        btn.innerHTML = ic(dark ? "sun" : "moon") + "<span>تم " + next + "</span>";
      } else {
        btn.innerHTML = ic(dark ? "sun" : "moon");
      }
    });
    $$("[data-theme-label]").forEach((el) => { el.textContent = dark ? "تاریک" : "روشن"; });
  }

  /* ------------------------------------------------------------------ */
  /* Titlebar                                                           */
  /* ------------------------------------------------------------------ */
  function buildTitlebar() {
    const el = $("#titlebar");
    if (!el) return;
    el.className = "titlebar";
    el.innerHTML = [
      '<button class="icon-btn mobile-only" data-sidebar-toggle aria-label="نمایش منو" title="منو">' + ic("menu") + "</button>",
      '<div class="tb-brand">',
      '<a class="brand" href="index.html" aria-label="DevTalks — خانه">',
      '<span class="logo"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 8-4 4 4 4"/><path d="M14.5 6 11 18"/><path d="m16 8 4 4-4 4"/></svg></span>',
      '<span class="brand-text"><span class="brand-name">Dev<span>Talks</span></span><span class="brand-sub">community // open source</span></span>',
      "</a></div>",
      '<div class="tb-divider"></div>',
      '<button class="cmdk" data-palette-open aria-label="جستجو و اجرای دستور — Ctrl K">' +
      ic("search") + '<span class="cmdk-label">جستجو در جامعه یا اجرای دستور…</span><kbd>⌘K</kbd></button>',
      '<div class="tb-actions">',
      '<span class="pill tb-pill"><span class="dot"></span> ۲٬۴۰۰ عضو</span>',
      '<a class="btn sm ghost" href="join.html" style="height:28px">' + ic("sparkles", "icon-sm") + " عضویت</a>",
      '<a class="icon-btn" href="https://github.com" target="_blank" rel="noopener" aria-label="گیت‌هاب DevTalks" title="گیت‌هاب">' + ic("github") + "</a>",
      '<button class="icon-btn" data-theme-toggle aria-label="تغییر تم" title="تغییر تم"></button>',
      '<a class="tb-avatar" href="member.html" aria-label="پروفایل من">س</a>',
      "</div>"
    ].join("");
  }

  /* ------------------------------------------------------------------ */
  /* Tabs & breadcrumbs                                                 */
  /* ------------------------------------------------------------------ */
  function buildTabs() {
    const el = $("#tabbar");
    if (!el) return;
    const base = ["index", "members", "events", "projects", "articles"];
    const list = base.slice();
    if (!list.includes(page)) {
      const after = { member: "members", event: "events", project: "projects", article: "articles", join: "index" }[page];
      const at = list.indexOf(after);
      list.splice(at + 1, 0, page);
    }
    el.innerHTML =
      list.map((key) => {
        const p = PAGES[key];
        return (
          '<a class="tab' + (key === page ? " active" : "") + '" href="' + p.file + '" title="' + p.tabFile + '">' +
          fileIc(p.tabFile) + "<span>" + p.tab + '</span><span class="tab-close" aria-hidden="true">' + ic("x", "icon-xs") + "</span></a>"
        );
      }).join("") +
      '<div class="tabbar-fill"></div>' +
      '<div class="tabbar-actions">' +
      '<button class="icon-btn" aria-label="تقسیم ویرایشگر" title="تقسیم ویرایشگر">' + ic("panel-right", "icon-sm") + "</button>" +
      '<button class="icon-btn" aria-label="تنظیمات چیدمان" title="تنظیمات چیدمان">' + ic("maximize", "icon-sm") + "</button>" +
      "</div>";
    $$(".tab-close", el).forEach((x) =>
      x.addEventListener("click", (e) => {
        e.preventDefault();
        e.stopPropagation();
        const tab = x.closest(".tab");
        if (tab.classList.contains("active")) {
          toast("تب فعال را نمی‌شود بست؛ اول تب دیگری را باز کن", "info");
          return;
        }
        tab.style.display = "none";
      })
    );
  }

  function buildCrumbs() {
    const el = $("#breadcrumbs");
    if (!el) return;
    const groupHref = { community: "index.html", events: "events.html", projects: "projects.html", articles: "articles.html" }[current.group] || "index.html";
    el.className = "crumbs";
    el.innerHTML =
      '<a href="index.html">DevTalks</a><span class="sep">' + ic("chevron-left", "icon-xs") + "</span>" +
      '<a href="' + groupHref + '">' + current.groupLabel + "</a><span class=\"sep\">" + ic("chevron-left", "icon-xs") + "</span>" +
      '<span class="crumb-current">' + fileIc(current.tabFile) + current.tree + "</span>" +
      '<div class="crumbs-actions">' +
      '<button class="icon-btn" aria-label="مسیر فایل" title="کپی مسیر">' + ic("copy", "icon-sm") + "</button>" +
      '<button class="icon-btn" aria-label="بیشتر" title="بیشتر">' + ic("sliders", "icon-sm") + "</button>" +
      "</div>";
  }

  /* ------------------------------------------------------------------ */
  /* Activity bar                                                       */
  /* ------------------------------------------------------------------ */
  function buildActivity() {
    const el = $("#activitybar");
    if (!el) return;
    const items = [
      { key: "home", icon: "home", label: "خانه", href: "index.html", active: page === "index" },
      { key: "search", icon: "search", label: "جستجو (⌘K)", action: "palette" },
      { key: "members", icon: "users", label: "اعضای جامعه", href: "members.html", active: page === "members" || page === "member" },
      { key: "events", icon: "calendar", label: "رویدادها", href: "events.html", active: page === "events" || page === "event" },
      { key: "projects", icon: "package", label: "پروژه‌ها", href: "projects.html", active: page === "projects" || page === "project" },
      { key: "articles", icon: "book-open", label: "مقالات", href: "articles.html", active: page === "articles" || page === "article" },
      { key: "join", icon: "sparkles", label: "عضویت در جامعه", href: "join.html", active: page === "join" }
    ];
    el.innerHTML =
      items.map((i) =>
        (i.href
          ? '<a class="act-btn' + (i.active ? " active" : "") + '" href="' + i.href + '" aria-label="' + i.label + '">' + ic(i.icon) + '<span class="act-tip">' + i.label + "</span></a>"
          : '<button class="act-btn" data-palette-open aria-label="' + i.label + '">' + ic(i.icon) + '<span class="act-tip">' + i.label + "</span></button>")
      ).join("") +
      '<div class="act-spacer"></div>' +
      '<button class="act-btn" data-palette-open aria-label="تنظیمات" title="تنظیمات">' + ic("sliders") + '<span class="act-tip">تنظیمات</span></button>' +
      '<a class="act-btn" href="https://github.com" target="_blank" rel="noopener" aria-label="گیت‌هاب">' + ic("github") + '<span class="act-tip">GitHub</span></a>' +
      '<a href="member.html" aria-label="پروفایل من" class="act-avatar">س</a>';
  }

  /* ------------------------------------------------------------------ */
  /* Sidebar                                                            */
  /* ------------------------------------------------------------------ */
  const TREE = [
    { folder: "community", files: [["index.html", "index", "index.html"], ["members.html", "members", "members.html"], ["sara-ahmadi.md", "member", "member.html"], ["join.md", "join", "join.html"]] },
    { folder: "events", files: [["events.html", "events", "events.html"], ["devtalks-24.md", "event", "event.html"]] },
    { folder: "projects", files: [["projects.html", "projects", "projects.html"], ["taash.md", "project", "project.html"]] },
    { folder: "articles", files: [["articles.html", "articles", "articles.html"], ["why-rust.md", "article", "article.html"]] }
  ];

  function buildSidebar() {
    const el = $("#sidebar");
    if (!el) return;
    let outlineHTML = "";
    const tpl = $("#page-outline");
    if (tpl) {
      outlineHTML =
        '<div class="outline"><div class="side-subhead">' + ic("list", "icon-xs") + " OUTLINE</div>" +
        '<div class="outline-list">' + tpl.innerHTML + "</div></div>";
    }
    el.innerHTML =
      '<div class="side-head"><span>EXPLORER</span>' +
      '<button class="icon-btn" aria-label="فایل جدید" title="فایل جدید">' + ic("plus", "icon-sm") + "</button>" +
      '<button class="icon-btn" aria-label="بستن همه" title="بستن همه">' + ic("chevron-up", "icon-sm") + "</button>" +
      "</div>" +
      '<div class="side-scroll">' +
      '<div class="tree">' +
      TREE.map((g) => {
        const open = g.files.some((f) => f[1] === page);
        return (
          '<div class="tree-group">' +
          '<button class="tree-folder" aria-expanded="' + (open ? "true" : "false") + '">' +
          ic("chevron-down", "icon-xs chev") + ic("folder-open", "icon-sm folder-ic") + "<span>" + g.folder + "</span></button>" +
          '<div class="tree-files"' + (open ? "" : " hidden") + ">" +
          g.files.map((f) =>
            '<a class="tree-file' + (f[1] === page ? " active" : "") + '" href="' + f[2] + '">' +
            fileIc(f[0]) + '<span class="file-label">' + f[0] + "</span></a>"
          ).join("") +
          "</div></div>"
        );
      }).join("") +
      "</div>" + outlineHTML +
      '<div class="side-card">' +
      '<div class="side-card-top">' + ic("users", "icon-sm") + '<span class="side-card-title">جامعه DevTalks</span></div>' +
      '<div class="avatars">' +
      '<span class="av" style="--a1:#2f81f7;--a2:#a371f7">س</span>' +
      '<span class="av" style="--a1:#1f9d8f;--a2:#3fb950">ا</span>' +
      '<span class="av" style="--a1:#f778ba;--a2:#d29922">ن</span>' +
      '<span class="av" style="--a1:#e85d4a;--a2:#bc8cff">ر</span>' +
      '<span class="more">+۲k</span>' +
      "</div>" +
      '<div class="side-card-stat">' + ic("activity", "icon-xs") + "<span><b>۳۸</b> فعالیت این هفته</span></div>" +
      "<p>پروژه‌های متن‌باز، رویدادها و آدم‌هایی که با هم می‌سازند.</p>" +
      '<a class="btn sm primary" href="join.html">' + ic("sparkles", "icon-xs") + " عضویت در جامعه</a>" +
      "</div></div>";

    $$(".tree-folder", el).forEach((btn) => {
      btn.addEventListener("click", () => {
        const files = btn.nextElementSibling;
        const open = btn.getAttribute("aria-expanded") === "true";
        btn.setAttribute("aria-expanded", String(!open));
        files.hidden = open;
        if (!open && files.querySelector(".active")) {
          // keep current file visible
        }
      });
    });

    if (!$(".sidebar-backdrop")) {
      const back = D.createElement("div");
      back.className = "sidebar-backdrop";
      back.setAttribute("data-sidebar-backdrop", "");
      D.body.appendChild(back);
      back.addEventListener("click", closeSidebar);
    }
  }

  function openSidebar() {
    const s = $("#sidebar");
    if (!s) return;
    s.classList.add("open");
    const b = $("[data-sidebar-backdrop]");
    if (b) b.classList.add("show");
  }
  function closeSidebar() {
    const s = $("#sidebar");
    if (!s) return;
    s.classList.remove("open");
    const b = $("[data-sidebar-backdrop]");
    if (b) b.classList.remove("show");
  }

  /* ------------------------------------------------------------------ */
  /* Statusbar                                                          */
  /* ------------------------------------------------------------------ */
  function buildStatus() {
    const el = $("#statusbar");
    if (!el) return;
    el.className = "statusbar";
    el.innerHTML =
      '<span class="status-item" title="شاخه اصلی">' + ic("git-branch") + '<span class="mono" style="direction:ltr">main*</span></span>' +
      '<span class="status-item hide-xs" title="همگام‌سازی">' + ic("refresh") + "<span>۰ ↓ ۲ ↑</span></span>" +
      '<span class="status-item hide-sm" title="خطاها">' + ic("alert-circle") + "<span>۰</span></span>" +
      '<span class="status-item hide-sm" title="هشدارها">' + ic("info") + "<span>۲</span></span>" +
      '<span class="status-fill"></span>' +
      '<span class="status-item hide-sm">DevTalks/community</span>' +
      '<span class="status-item hide-sm">UTF-8</span>' +
      '<span class="status-item hide-sm">HTML</span>' +
      '<span class="status-item">فارسی</span>' +
      '<button class="status-item" data-theme-toggle aria-label="تغییر تم"></button>' +
      '<span class="status-item status-clock" id="statusClock" title="زمان تهران"></span>';
  }

  function startClock() {
    const el = $("#statusClock");
    if (!el) return;
    const fmt = new Intl.DateTimeFormat("fa-IR", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Tehran" });
    const tick = () => { el.textContent = fmt.format(new Date()); };
    tick();
    setInterval(tick, 20000);
  }

  /* ------------------------------------------------------------------ */
  /* Footer                                                             */
  /* ------------------------------------------------------------------ */
  function buildFooter() {
    const pageEl = $(".page");
    if (!pageEl || $(".site-footer", pageEl)) return;
    const footer = D.createElement("footer");
    footer.className = "site-footer";
    footer.innerHTML =
      '<div class="footer-grid">' +
      '<div class="footer-brand">' +
      '<a class="brand" href="index.html" aria-label="DevTalks">' +
      '<span class="logo"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"><path d="m9 8-4 4 4 4"/><path d="M14.5 6 11 18"/><path d="m16 8 4 4-4 4"/></svg></span>' +
      '<span class="brand-text"><span class="brand-name">Dev<span>Talks</span></span><span class="brand-sub">community // open source</span></span>' +
      "</a>" +
      "<p>جامعه‌ای باز از توسعه‌دهنده‌های ایرانی؛ برای یادگیری عملی، ساختن پروژه‌های متن‌باز و رشد کنار هم.</p>" +
      '<div class="meta-row" style="margin-top:10px"><span class="item">' + ic("map-pin", "icon-xs") + " تهران / آنلاین</span><span class=\"item\">" + ic("globe", "icon-xs") + " devtalks.ir</span></div>" +
      "</div>" +
      '<div class="footer-col"><h4>community</h4>' +
      '<a href="members.html">اعضای جامعه</a><a href="events.html">رویدادها</a><a href="projects.html">پروژه‌ها</a><a href="join.html">عضویت</a></div>' +
      '<div class="footer-col"><h4>resources</h4>' +
      '<a href="articles.html">مقالات</a><a href="join.html#faq">قوانین جامعه</a><a href="projects.html">متن‌باز</a><a href="join.html#faq">سوالات متداول</a></div>' +
      '<div class="footer-news"><h4 style="font-size:10px;font-family:var(--font-mono);letter-spacing:.08em;color:var(--muted-2);text-transform:uppercase;margin-bottom:8px">newsletter</h4>' +
      "<p>هر دو هفته یک ایمیل: رویداد بعدی، پروژه‌های تازه و بهترین یادداشت‌های فنی.</p>" +
      '<form class="news-form" data-newsletter><input class="input" type="email" placeholder="you@example.com" aria-label="ایمیل خبرنامه" required><button class="btn primary" aria-label="عضویت در خبرنامه">' + ic("send", "icon-sm") + "</button></form>" +
      "</div></div>" +
      '<div class="footer-bottom"><span>© ۱۴۰۵ DevTalks</span><span class="dot-sep">·</span><span>ساخته‌شده با کد، قهوه و کمی stubbornness</span>' +
      '<span class="mono">v2.4.0</span>' +
      '<div class="footer-socials">' +
      '<a class="icon-btn" href="https://github.com" target="_blank" rel="noopener" aria-label="GitHub">' + ic("github", "icon-sm") + "</a>" +
      '<a class="icon-btn" href="mailto:hello@devtalks.ir" aria-label="ایمیل">' + ic("mail", "icon-sm") + "</a>" +
      '<a class="icon-btn" href="join.html" aria-label="تلگرام">' + ic("send", "icon-sm") + "</a>" +
      "</div></div>";
    pageEl.appendChild(footer);
  }

  /* ------------------------------------------------------------------ */
  /* Command palette                                                    */
  /* ------------------------------------------------------------------ */
  const SEARCH_DATA = [
    { group: "صفحه‌ها", kind: "page", icon: "file-text", title: "خانه", sub: "index.html — نمای کلی جامعه", href: "index.html" },
    { group: "صفحه‌ها", kind: "page", icon: "users", title: "اعضای جامعه", sub: "members.html — ۲٬۴۰۰ توسعه‌دهنده", href: "members.html" },
    { group: "صفحه‌ها", kind: "page", icon: "user", title: "پروفایل سارا احمدی", sub: "member.html — مهندس فرانت‌اند", href: "member.html" },
    { group: "صفحه‌ها", kind: "page", icon: "calendar", title: "رویدادها", sub: "events.html — آینده و برگزارشده", href: "events.html" },
    { group: "صفحه‌ها", kind: "page", icon: "calendar-check", title: "DevTalks #24", sub: "event.html — معماری رویدادمحور", href: "event.html" },
    { group: "صفحه‌ها", kind: "page", icon: "package", title: "پروژه‌ها", sub: "projects.html — متن‌باز", href: "projects.html" },
    { group: "صفحه‌ها", kind: "page", icon: "code", title: "پروژه تاش", sub: "project.html — دیزاین سیستم راست‌چین", href: "project.html" },
    { group: "صفحه‌ها", kind: "page", icon: "book-open", title: "مقالات", sub: "articles.html — یادداشت‌های فنی", href: "articles.html" },
    { group: "صفحه‌ها", kind: "page", icon: "pen", title: "چرا Rust؟", sub: "article.html — زیرساخت", href: "article.html" },
    { group: "صفحه‌ها", kind: "page", icon: "sparkles", title: "عضویت در جامعه", sub: "join.html — فرم درخواست", href: "join.html" },
    { group: "اعضا", kind: "member", icon: "user", title: "سارا احمدی", sub: "Frontend Engineer — @saraahmadi", href: "member.html" },
    { group: "اعضا", kind: "member", icon: "user", title: "امیرحسین کریمی", sub: "Backend Engineer — Go", href: "members.html" },
    { group: "اعضا", kind: "member", icon: "user", title: "نگار موسوی", sub: "ML Engineer — RAG", href: "members.html" },
    { group: "اعضا", kind: "member", icon: "user", title: "مریم رستمی", sub: "Platform Engineer — Kubernetes", href: "members.html" },
    { group: "رویدادها", kind: "event", icon: "calendar", title: "DevTalks #24 — معماری رویدادمحور", sub: "۱۲ دی ۱۴۰۵ — آنلاین", href: "event.html" },
    { group: "رویدادها", kind: "event", icon: "calendar", title: "هکاتون متن‌باز پاییز", sub: "۲۵ آذر ۱۴۰۵ — تهران", href: "events.html" },
    { group: "رویدادها", kind: "event", icon: "calendar", title: "کارگاه Rust برای مبتدی‌ها", sub: "۳ بهمن ۱۴۰۵ — آنلاین", href: "events.html" },
    { group: "پروژه‌ها", kind: "project", icon: "package", title: "تاش", sub: "Design system — TypeScript", href: "project.html" },
    { group: "پروژه‌ها", kind: "project", icon: "terminal", title: "نجوا", sub: "HTTP client — Go", href: "projects.html" },
    { group: "پروژه‌ها", kind: "project", icon: "database", title: "پرسمان", sub: "RAG فارسی — Python", href: "projects.html" },
    { group: "مقالات", kind: "article", icon: "book-open", title: "چرا تیم ما Rust را انتخاب کرد؟", sub: "علی تهرانی — ۱۲ دقیقه", href: "article.html" },
    { group: "مقالات", kind: "article", icon: "book-open", title: "طراحی دیزاین سیستم راست‌چین", sub: "سارا احمدی — ۹ دقیقه", href: "articles.html" },
    { group: "مقالات", kind: "article", icon: "book-open", title: "RAG فارسی؛ درس‌هایی از پرسمان", sub: "نگار موسوی — ۱۵ دقیقه", href: "articles.html" },
    { group: "دستورها", kind: "action", icon: "sun", title: "تغییر تم روشن / تاریک", sub: "ظاهر سایت را عوض کن", action: "theme" },
    { group: "دستورها", kind: "action", icon: "copy", title: "کپی ایمیل جامعه", sub: "hello@devtalks.ir", action: "email" },
    { group: "دستورها", kind: "action", icon: "github", title: "باز کردن گیت‌هاب DevTalks", sub: "github.com/devtalks", action: "github" }
  ];

  let paletteEl = null;
  let paletteInput = null;
  let paletteResults = null;
  let activeIndex = 0;
  let paletteItems = [];
  let lastFocus = null;

  function normalize(s) {
    return toEnDigits(String(s).toLowerCase())
      .replace(/[يى]/g, "ی").replace(/ك/g, "ک")
      .replace(/[أإآ]/g, "ا").replace(/[\u200c\u200f\u200e]/g, " ")
      .replace(/\s+/g, " ").trim();
  }

  function buildPalette() {
    paletteEl = D.createElement("div");
    paletteEl.className = "palette-backdrop";
    paletteEl.hidden = true;
    paletteEl.innerHTML =
      '<div class="palette" role="dialog" aria-modal="true" aria-label="پالت دستورات">' +
      '<div class="palette-input">' + ic("search") +
      '<input type="text" placeholder="جستجوی صفحه، عضو، رویداد، پروژه…" aria-label="جستجو" autocomplete="off" spellcheck="false">' +
      '<kbd>ESC</kbd></div>' +
      '<div class="palette-results"></div>' +
      '<div class="palette-foot"><span class="keys"><kbd>↑</kbd><kbd>↓</kbd> حرکت</span><span class="keys"><kbd>↵</kbd> باز کردن</span><span class="keys"><kbd>ESC</kbd> بستن</span><span class="brand-note">DevTalks command palette</span></div>' +
      "</div>";
    D.body.appendChild(paletteEl);
    paletteInput = $("input", paletteEl);
    paletteResults = $(".palette-results", paletteEl);
    paletteEl.addEventListener("click", (e) => { if (e.target === paletteEl) closePalette(); });
    paletteInput.addEventListener("input", () => renderPalette(paletteInput.value));
    paletteInput.addEventListener("keydown", onPaletteKey);
    paletteResults.addEventListener("mousemove", (e) => {
      const btn = e.target.closest(".palette-item");
      if (btn) setActive(+btn.dataset.index, false);
    });
  }

  function openPalette() {
    if (!paletteEl) buildPalette();
    lastFocus = D.activeElement;
    paletteEl.hidden = false;
    paletteInput.value = "";
    renderPalette("");
    requestAnimationFrame(() => paletteInput.focus());
  }
  function closePalette() {
    if (!paletteEl) return;
    paletteEl.hidden = true;
    if (lastFocus && lastFocus.focus) lastFocus.focus();
  }

  function renderPalette(q) {
    const query = normalize(q);
    let items = SEARCH_DATA;
    if (query) {
      items = SEARCH_DATA.filter((it) => {
        const hay = normalize([it.title, it.sub, it.group, it.kind].join(" "));
        return query.split(" ").every((t) => hay.includes(t));
      });
    } else {
      items = SEARCH_DATA;
    }
    activeIndex = 0;
    paletteItems = items;
    if (!items.length) {
      paletteResults.innerHTML = '<div class="palette-empty">چیزی پیدا نشد. یک عبارت دیگر امتحان کن.</div>';
      return;
    }
    let html = "";
    let group = "";
    items.forEach((it, i) => {
      if (it.group !== group) {
        group = it.group;
        html += '<div class="palette-group">' + group + "</div>";
      }
      html +=
        '<button class="palette-item' + (i === 0 ? " is-active" : "") + '" data-index="' + i + '">' +
        '<span class="p-ic">' + ic(it.icon, "icon-sm") + "</span>" +
        '<span class="p-text"><b>' + it.title + "</b><span>" + it.sub + "</span></span>" +
        '<span class="p-kind">' + it.kind + "</span></button>";
    });
    paletteResults.innerHTML = html;
    $$(".palette-item", paletteResults).forEach((btn) => {
      btn.addEventListener("click", () => activatePaletteItem(+btn.dataset.index));
    });
    requestAnimationFrame(() => setActive(0, false));
  }

  function setActive(i, scroll) {
    if (!paletteItems.length) return;
    activeIndex = (i + paletteItems.length) % paletteItems.length;
    $$(".palette-item", paletteResults).forEach((b) => b.classList.toggle("is-active", +b.dataset.index === activeIndex));
    if (scroll !== false) {
      const el = $('.palette-item[data-index="' + activeIndex + '"]', paletteResults);
      if (el) el.scrollIntoView({ block: "nearest" });
    }
  }

  function activatePaletteItem(i) {
    const it = paletteItems[i];
    if (!it) return;
    closePalette();
    if (it.href) {
      window.location.href = it.href;
    } else if (it.action === "theme") {
      applyTheme(currentTheme() === "dark" ? "light" : "dark", true);
    } else if (it.action === "email") {
      copyText("hello@devtalks.ir", "ایمیل کپی شد: hello@devtalks.ir");
    } else if (it.action === "github") {
      window.open("https://github.com", "_blank", "noopener");
    }
  }

  function onPaletteKey(e) {
    if (e.key === "ArrowDown") { e.preventDefault(); setActive(activeIndex + 1); }
    else if (e.key === "ArrowUp") { e.preventDefault(); setActive(activeIndex - 1); }
    else if (e.key === "Enter") { e.preventDefault(); activatePaletteItem(activeIndex); }
    else if (e.key === "Escape") { e.preventDefault(); closePalette(); }
  }

  /* ------------------------------------------------------------------ */
  /* Toast & clipboard                                                  */
  /* ------------------------------------------------------------------ */
  let toastTimer = null;
  function toast(msg, iconName) {
    let el = $(".toast");
    if (!el) {
      el = D.createElement("div");
      el.className = "toast";
      el.setAttribute("role", "status");
      D.body.appendChild(el);
    }
    el.innerHTML = ic(iconName || "check-circle", "icon-sm") + "<span>" + msg + "</span>";
    el.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove("show"), 2600);
  }

  function copyText(text, message) {
    const done = () => toast(message || "کپی شد");
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(done).catch(fallback);
    } else fallback();
    function fallback() {
      const ta = D.createElement("textarea");
      ta.value = text;
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      D.body.appendChild(ta);
      ta.select();
      try { D.execCommand("copy"); done(); } catch (e) { toast("کپی انجام نشد"); }
      ta.remove();
    }
  }

  /* ------------------------------------------------------------------ */
  /* Countdown                                                          */
  /* ------------------------------------------------------------------ */
  function initCountdowns() {
    const nodes = $$("[data-countdown]");
    if (!nodes.length) return;
    const tick = () => {
      const now = Date.now();
      nodes.forEach((el) => {
        const target = new Date(el.getAttribute("data-countdown")).getTime();
        let diff = Math.max(0, target - now);
        const d = Math.floor(diff / 86400000);
        const h = Math.floor((diff % 86400000) / 3600000);
        const m = Math.floor((diff % 3600000) / 60000);
        const s = Math.floor((diff % 60000) / 1000);
        const parts = el.querySelectorAll("[data-cd]");
        const vals = { d: d, h: h, m: m, s: s };
        parts.forEach((p) => { p.textContent = toFa(String(vals[p.getAttribute("data-cd")]).padStart(2, "0")); });
        if (diff === 0) {
          el.setAttribute("title", "در حال برگزاری");
        }
      });
    };
    tick();
    setInterval(tick, 1000);
  }

  /* ------------------------------------------------------------------ */
  /* Content tabs                                                       */
  /* ------------------------------------------------------------------ */
  function initTabs() {
    $$("[data-tabs]").forEach((scope) => {
      const buttons = $$("[data-tab]", scope);
      const panels = $$("[data-panel]", scope);
      buttons.forEach((btn) => {
        btn.addEventListener("click", () => {
          const key = btn.getAttribute("data-tab");
          buttons.forEach((b) => {
            b.classList.toggle("active", b === btn);
            b.setAttribute("aria-selected", String(b === btn));
          });
          panels.forEach((p) => {
            const on = p.getAttribute("data-panel") === key;
            p.hidden = !on;
            if (on) p.classList.add("is-shown");
          });
        });
      });
    });
  }

  /* ------------------------------------------------------------------ */
  /* Heatmap                                                            */
  /* ------------------------------------------------------------------ */
  function initHeatmaps() {
    $$("[data-heatmap]").forEach((host) => {
      const seed = parseInt(host.getAttribute("data-seed") || "7", 10);
      const weeks = 53;
      const cells = [];
      let prev = 0;
      for (let i = 0; i < weeks * 7; i++) {
        const n = Math.abs(Math.sin((i + seed) * 0.73) * Math.cos((i + seed) * 0.21));
        let lvl = n > 0.86 ? 4 : n > 0.7 ? 3 : n > 0.48 ? 2 : n > 0.26 ? 1 : 0;
        if (lvl === 4 && prev === 4 && Math.random() > 0.55) lvl = 3;
        prev = lvl;
        const count = lvl === 0 ? 0 : lvl === 1 ? 1 + (i % 3) : lvl === 2 ? 4 + (i % 4) : lvl === 3 ? 8 + (i % 5) : 13 + (i % 6);
        cells.push('<span class="heat-cell l' + lvl + '" title="' + toFa(count) + ' فعالیت"></span>');
      }
      const months = ["فروردین", "اردیبهشت", "خرداد", "تیر", "مرداد", "شهریور", "مهر", "آبان", "آذر", "دی", "بهمن", "اسفند"];
      const starts = [0, 4, 9, 13, 17, 22, 26, 30, 35, 39, 43, 48];
      const monthHTML = months.map((m, i) => '<span style="grid-column:' + (starts[i] + 1) + " / span 4\">" + m + "</span>").join("");
      host.innerHTML =
        '<div class="heat-head"><div><b style="font-size:12px">' + toFa(487) + " فعالیت در سال گذشته</b>" +
        '<div class="sub">کامیت، ریویو، ایشو و رویداد — مثل یک مخزن زنده.</div></div>' +
        '<span class="badge green"><span class="dot"></span> ۱۲ روز پیاپی</span></div>' +
        '<div class="heat-scroll"><div class="heat">' +
        '<div class="heat-months">' + monthHTML + "</div>" +
        '<div class="heat-body"><div class="heat-days"><span></span><span>د</span><span></span><span>چ</span><span></span><span>ج</span><span></span></div>' +
        '<div class="heat-grid">' + cells.join("") + "</div></div>" +
        '<div class="heat-legend"><span>کم</span>' +
        '<span class="heat-cell l0"></span><span class="heat-cell l1"></span><span class="heat-cell l2"></span><span class="heat-cell l3"></span><span class="heat-cell l4"></span>' +
        "<span>زیاد</span></div>" +
        "</div></div>";
      const scroller = $(".heat-scroll", host);
      if (scroller && scroller.scrollWidth > scroller.clientWidth) scroller.scrollLeft = scroller.scrollWidth;
    });
  }

  /* ------------------------------------------------------------------ */
  /* Filters                                                            */
  /* ------------------------------------------------------------------ */
  function setChipActive(chips, active) {
    chips.forEach((c) => c.classList.toggle("active", c === active));
  }

  function initMembersFilter() {
    const search = $("#memberSearch");
    const chips = $$("[data-mfilter]");
    const cards = $$("[data-member-card]");
    const count = $("#memberCount");
    const empty = $("#membersEmpty");
    if (!cards.length) return;
    let filter = "all";
    const apply = () => {
      const q = normalize(search ? search.value : "");
      let shown = 0;
      cards.forEach((card) => {
        const roles = card.getAttribute("data-role") || "";
        const text = normalize(card.textContent);
        const okFilter = filter === "all" || roles.split(" ").includes(filter);
        const okSearch = !q || q.split(" ").every((t) => text.includes(t));
        const on = okFilter && okSearch;
        card.hidden = !on;
        if (on) shown++;
      });
      if (count) count.textContent = toFa(shown) + " عضو";
      if (empty) empty.hidden = shown !== 0;
    };
    chips.forEach((chip) =>
      chip.addEventListener("click", () => {
        filter = chip.getAttribute("data-mfilter");
        setChipActive(chips, chip);
        apply();
      })
    );
    if (search) search.addEventListener("input", apply);
    apply();
  }

  function initProjectsFilter() {
    const search = $("#projectSearch");
    const chips = $$("[data-pfilter]");
    const cards = $$("[data-project-card]");
    const count = $("#projectCount");
    const empty = $("#projectsEmpty");
    const sort = $("#projectSort");
    const grid = $("#projectGrid");
    if (!cards.length) return;
    let filter = "all";
    const apply = () => {
      const q = normalize(search ? search.value : "");
      let shown = 0;
      cards.forEach((card) => {
        const langs = card.getAttribute("data-lang") || "";
        const text = normalize(card.textContent);
        const okFilter = filter === "all" || langs.split(" ").includes(filter);
        const okSearch = !q || q.split(" ").every((t) => text.includes(t));
        const on = okFilter && okSearch;
        card.hidden = !on;
        if (on) shown++;
      });
      if (count) count.textContent = toFa(shown) + " پروژه";
      if (empty) empty.hidden = shown !== 0;
    };
    chips.forEach((chip) =>
      chip.addEventListener("click", () => {
        filter = chip.getAttribute("data-pfilter");
        setChipActive(chips, chip);
        apply();
      })
    );
    if (search) search.addEventListener("input", apply);
    if (sort && grid) {
      sort.addEventListener("change", () => {
        const v = sort.value;
        const arr = cards.slice();
        arr.sort((a, b) => {
          if (v === "stars") return (+b.dataset.stars || 0) - (+a.dataset.stars || 0);
          if (v === "updated") return (+b.dataset.updated || 0) - (+a.dataset.updated || 0);
          return (a.dataset.name || "").localeCompare(b.dataset.name || "");
        });
        arr.forEach((c) => grid.appendChild(c));
        apply();
      });
    }
    apply();
  }

  function initArticlesFilter() {
    const search = $("#articleSearch");
    const chips = $$("[data-afilter]");
    const cards = $$("[data-article-card]");
    const count = $("#articleCount");
    const empty = $("#articlesEmpty");
    if (!cards.length) return;
    let filter = "all";
    const apply = () => {
      const q = normalize(search ? search.value : "");
      let shown = 0;
      cards.forEach((card) => {
        const tags = card.getAttribute("data-tags") || "";
        const text = normalize(card.textContent);
        const okFilter = filter === "all" || tags.split(" ").includes(filter);
        const okSearch = !q || q.split(" ").every((t) => text.includes(t));
        const on = okFilter && okSearch;
        card.hidden = !on;
        if (on) shown++;
      });
      if (count) count.textContent = toFa(shown) + " مقاله";
      if (empty) empty.hidden = shown !== 0;
    };
    chips.forEach((chip) =>
      chip.addEventListener("click", () => {
        filter = chip.getAttribute("data-afilter");
        setChipActive(chips, chip);
        apply();
      })
    );
    if (search) search.addEventListener("input", apply);
    apply();
  }

  function initEventsFilter() {
    const chips = $$("[data-efilter]");
    const cards = $$("[data-event-item]");
    const empty = $("#eventsEmpty");
    if (!cards.length) return;
    let filter = "all";
    const apply = () => {
      let shown = 0;
      cards.forEach((card) => {
        const status = card.getAttribute("data-status") || "";
        const format = card.getAttribute("data-format") || "";
        let on = true;
        if (filter === "upcoming") on = status === "upcoming";
        else if (filter === "past") on = status === "past";
        else if (filter === "online") on = format === "online";
        else if (filter === "inperson") on = format === "inperson";
        card.hidden = !on;
        if (on) shown++;
      });
      $$("[data-event-section]").forEach((sec) => {
        sec.hidden = !$$("[data-event-item]", sec).some((c) => !c.hidden);
      });
      if (empty) empty.hidden = shown !== 0;
    };
    chips.forEach((chip) =>
      chip.addEventListener("click", () => {
        filter = chip.getAttribute("data-efilter");
        setChipActive(chips, chip);
        apply();
      })
    );
    apply();
  }

  /* ------------------------------------------------------------------ */
  /* Scroll: progress, toc, reveal                                      */
  /* ------------------------------------------------------------------ */
  function initScrollProgress() {
    const bar = $("#readProgress i");
    const scroller = $("#editorScroll");
    if (!bar || !scroller) return;
    const update = () => {
      const max = scroller.scrollHeight - scroller.clientHeight;
      const p = max > 0 ? Math.min(100, Math.max(0, (scroller.scrollTop / max) * 100)) : 0;
      bar.style.width = p + "%";
    };
    scroller.addEventListener("scroll", update, { passive: true });
    update();
  }

  function initToc() {
    const links = $$(".toc-list a[href^='#']");
    if (!links.length) return;
    const scroller = $("#editorScroll");
    const headings = links.map((a) => D.getElementById(a.getAttribute("href").slice(1))).filter(Boolean);
    if (!headings.length) return;
    const setActive = (id) => links.forEach((a) => a.classList.toggle("active", a.getAttribute("href") === "#" + id));
    if ("IntersectionObserver" in window) {
      const obs = new IntersectionObserver(
        (entries) => {
          const visible = entries.filter((e) => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
          if (visible[0]) setActive(visible[0].target.id);
        },
        { root: scroller, rootMargin: "-80px 0px -68% 0px", threshold: 0 }
      );
      headings.forEach((h) => obs.observe(h));
    }
    links.forEach((a) =>
      a.addEventListener("click", (e) => {
        const target = D.getElementById(a.getAttribute("href").slice(1));
        if (target) {
          e.preventDefault();
          target.scrollIntoView({ behavior: "smooth", block: "start" });
          history.replaceState(null, "", a.getAttribute("href"));
        }
      })
    );
  }

  function initReveal() {
    const els = $$("[data-reveal]");
    if (!els.length || !("IntersectionObserver" in window)) return;
    els.forEach((el) => el.classList.add("will-reveal"));
    const obs = new IntersectionObserver(
      (entries) => {
        entries.forEach((e) => {
          if (e.isIntersecting) {
            e.target.classList.add("in");
            obs.unobserve(e.target);
          }
        });
      },
      { threshold: 0.06, rootMargin: "0px 0px -30px 0px" }
    );
    els.forEach((el) => obs.observe(el));
  }

  /* ------------------------------------------------------------------ */
  /* Forms & misc                                                       */
  /* ------------------------------------------------------------------ */
  function initForms() {
    $$("[data-success]").forEach((form) => {
      const successSel = form.getAttribute("data-success");
      const ticketSel = form.getAttribute("data-ticket");
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        if (!form.reportValidity()) return;
        const success = $(successSel);
        if (success) {
          form.hidden = true;
          success.hidden = false;
          const ticket = ticketSel ? $(ticketSel) : null;
          if (ticket) ticket.textContent = "DT-1405-" + Math.floor(1000 + Math.random() * 9000);
          success.scrollIntoView({ behavior: "smooth", block: "center" });
          toast("درخواست ثبت شد — خوش آمدی!");
        }
      });
    });

    $$("[data-newsletter]").forEach((form) => {
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        form.reset();
        toast("در خبرنامه ثبت شد. اولین ایمیل جمعه است.");
      });
    });

    $$("[data-toast]").forEach((btn) => {
      btn.addEventListener("click", () => toast(btn.getAttribute("data-toast")));
    });

    $$("[data-copy]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const val = btn.getAttribute("data-copy");
        copyText(val, btn.getAttribute("data-copy-message") || "کپی شد");
        const old = btn.innerHTML;
        btn.classList.add("copied");
        btn.innerHTML = ic("check", "icon-sm");
        setTimeout(() => { btn.innerHTML = old; btn.classList.remove("copied"); }, 1400);
      });
    });

    $$(".faq details").forEach((d) => {
      d.addEventListener("toggle", () => {
        if (d.open) {
          $$(".faq details").forEach((o) => { if (o !== d) o.open = false; });
        }
      });
    });
  }

  /* ------------------------------------------------------------------ */
  /* Boot                                                               */
  /* ------------------------------------------------------------------ */
  function boot() {
    buildTitlebar();
    buildTabs();
    buildCrumbs();
    buildActivity();
    buildSidebar();
    buildStatus();
    buildFooter();

    renderThemeButtons();
    startClock();
    initCountdowns();
    initTabs();
    initHeatmaps();
    initMembersFilter();
    initProjectsFilter();
    initArticlesFilter();
    initEventsFilter();
    initScrollProgress();
    initToc();
    initReveal();
    initForms();

    if (window.DT && DT.hydrateIcons) DT.hydrateIcons(D);

    // global click delegation
    D.addEventListener("click", (e) => {
      const openBtn = e.target.closest("[data-palette-open]");
      if (openBtn) { e.preventDefault(); openPalette(); return; }
      if (e.target.closest("[data-theme-toggle]")) {
        applyTheme(currentTheme() === "dark" ? "light" : "dark", false);
        return;
      }
      if (e.target.closest("[data-sidebar-toggle]")) {
        openSidebar();
        return;
      }
      if (e.target.closest("#sidebar a")) closeSidebar();
      if (e.target.closest(".sidebar-backdrop")) closeSidebar();
      if (e.target.closest('a[href="#"]')) e.preventDefault();
      const tabLink = e.target.closest("[data-open-tab]");
      if (tabLink) {
        const btn = D.querySelector('[data-tabs] [data-tab="' + tabLink.getAttribute("data-open-tab") + '"]');
        if (btn) btn.click();
      }
    });

    D.addEventListener("keydown", (e) => {
      const tag = (e.target.tagName || "").toLowerCase();
      const typing = tag === "input" || tag === "textarea" || tag === "select" || e.target.isContentEditable;
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        if (paletteEl && !paletteEl.hidden) closePalette(); else openPalette();
      } else if (e.key === "Escape") {
        if (paletteEl && !paletteEl.hidden) closePalette();
        closeSidebar();
      } else if (e.key === "/" && !typing && (!paletteEl || paletteEl.hidden)) {
        e.preventDefault();
        openPalette();
      }
    });

    // smooth in-page anchors inside the editor scroller
    $$('a[href^="#"]').forEach((a) => {
      if (a.classList.contains("toc-link")) return;
      a.addEventListener("click", (e) => {
        const id = a.getAttribute("href");
        if (id.length < 2) return;
        const t = D.querySelector(id);
        if (!t) return;
        e.preventDefault();
        t.scrollIntoView({ behavior: "smooth", block: "start" });
      });
    });
  }

  if (D.readyState === "loading") D.addEventListener("DOMContentLoaded", boot);
  else boot();

  window.DT = window.DT || {};
  window.DT.toFa = toFa;
  window.DT.openPalette = openPalette;
  window.DT.toast = toast;
})();

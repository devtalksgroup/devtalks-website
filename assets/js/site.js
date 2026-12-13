/* DevTalks — public website interactions */
(function () {
  "use strict";

  const D = document;
  const $ = (s, r) => (r || D).querySelector(s);
  const $$ = (s, r) => Array.from((r || D).querySelectorAll(s));
  const auth = window.DT_AUTH;
  const ic = (n, c) => (window.DT ? window.DT.icon(n, c) : "");
  const SITE_ROOT_URL = (() => {
    const script = D.currentScript || D.querySelector('script[src*="assets/js/site.js"]');
    if (script && script.src) return new URL("../../", script.src);
    return new URL("./", location.href);
  })();
  const FA_DIGITS = ["۰", "۱", "۲", "۳", "۴", "۵", "۶", "۷", "۸", "۹"];
  const toFa = (v) => String(v).replace(/\d/g, (d) => FA_DIGITS[+d]).replace(/,/g, "٬");

  function normalize(value) {
    return String(value || "").toLowerCase()
      .replace(/[۰-۹]/g, (d) => String("۰۱۲۳۴۵۶۷۸۹".indexOf(d)))
      .replace(/[يى]/g, "ی").replace(/ك/g, "ک")
      .replace(/[أإآ]/g, "ا")
      .replace(/[\u200c\u200f\u200e]/g, " ")
      .replace(/\s+/g, " ").trim();
  }

  /* ------------------------------------------------------------------ */
  /* Theme                                                              */
  /* ------------------------------------------------------------------ */
  const THEMES = ["dark", "light"];

  function currentTheme() {
    const value = D.documentElement.getAttribute("data-theme");
    return THEMES.includes(value) ? value : "dark";
  }

  function renderThemeButtons() {
    const dark = currentTheme() === "dark";
    $$("[data-theme-toggle]").forEach((btn) => {
      const label = "تغییر به تم " + (dark ? "روشن" : "تاریک");
      btn.setAttribute("aria-label", label);
      btn.setAttribute("title", label);
      btn.innerHTML = ic(dark ? "sun" : "moon");
    });
    $$("[data-theme-label]").forEach((el) => { el.textContent = dark ? "تاریک" : "روشن"; });
  }

  function applyTheme(theme) {
    const next = THEMES.includes(theme) ? theme : "dark";
    D.documentElement.setAttribute("data-theme", next);
    try { localStorage.setItem("dt-theme", next); } catch (e) { /* ignore */ }
    const meta = $('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", next === "dark" ? "#090d13" : "#f3f6fa");
    renderThemeButtons();
  }

  /* ------------------------------------------------------------------ */
  /* Auth-aware UI                                                      */
  /* ------------------------------------------------------------------ */
  function refreshAuthUI() {
    const user = auth ? auth.currentUser() : null;
    $$('[data-auth="guest"]').forEach((el) => { el.hidden = !!user; });
    $$('[data-auth="user"]').forEach((el) => { el.hidden = !user; });
    $$("[data-user-name]").forEach((el) => { el.textContent = user ? auth.displayName(user) : ""; });
    $$("[data-user-initial]").forEach((el) => { el.textContent = user ? auth.initial(user) : "د"; });
    $$("[data-auth-gate]").forEach((el) => {
      el.setAttribute("data-authenticated", user ? "true" : "false");
    });
    D.documentElement.setAttribute("data-signed-in", user ? "true" : "false");
  }

  function toast(message, icon) {
    let el = $(".site-toast");
    if (!el) {
      el = D.createElement("div");
      el.className = "site-toast";
      el.setAttribute("role", "status");
      D.body.appendChild(el);
    }
    el.innerHTML = ic(icon || "check-circle", "icon-sm") + "<span>" + message + "</span>";
    el.classList.add("show");
    clearTimeout(el._timer);
    el._timer = setTimeout(() => el.classList.remove("show"), 3200);
  }

  function handleAuthGate(e) {
    const trigger = e.target.closest("[data-auth-gate]");
    if (!trigger) return;
    e.preventDefault();
    const next = trigger.getAttribute("data-next") || "app/index.html";
    const user = auth ? auth.currentUser() : null;
    if (user) {
      location.href = new URL(next, SITE_ROOT_URL).href;
    } else {
      const login = new URL("login.html", SITE_ROOT_URL);
      login.searchParams.set("next", next);
      location.href = login.href;
    }
  }

  /* ------------------------------------------------------------------ */
  /* Header & mobile navigation                                         */
  /* ------------------------------------------------------------------ */
  function initHeader() {
    const header = $("[data-site-header]");
    if (header) {
      const onScroll = () => header.classList.toggle("is-scrolled", window.scrollY > 12);
      window.addEventListener("scroll", onScroll, { passive: true });
      onScroll();
    }

    const toggle = $("[data-nav-toggle]");
    const nav = $("#siteNav");
    const close = () => {
      D.body.classList.remove("nav-open");
      if (toggle) toggle.setAttribute("aria-expanded", "false");
    };
    if (toggle) {
      toggle.addEventListener("click", () => {
        const open = D.body.classList.toggle("nav-open");
        toggle.setAttribute("aria-expanded", open ? "true" : "false");
      });
    }
    if (nav) $$("a", nav).forEach((a) => a.addEventListener("click", close));
    D.addEventListener("keydown", (e) => { if (e.key === "Escape") close(); });
    D.addEventListener("click", (e) => {
      if (!D.body.classList.contains("nav-open")) return;
      if (e.target.closest("#siteNav") || e.target.closest("[data-nav-toggle]")) return;
      close();
    });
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
        const values = {
          d: Math.floor(diff / 86400000),
          h: Math.floor((diff % 86400000) / 3600000),
          m: Math.floor((diff % 3600000) / 60000),
          s: Math.floor((diff % 60000) / 1000)
        };
        $$("[data-cd]", el).forEach((part) => {
          part.textContent = toFa(String(values[part.getAttribute("data-cd")] || 0).padStart(2, "0"));
        });
        el.classList.toggle("is-live", diff === 0);
      });
    };
    tick();
    setInterval(tick, 1000);
  }

  /* ------------------------------------------------------------------ */
  /* Reveal                                                             */
  /* ------------------------------------------------------------------ */
  function initReveal() {
    const nodes = $$("[data-reveal]");
    if (!nodes.length || !("IntersectionObserver" in window)) {
      nodes.forEach((el) => el.classList.add("in"));
      return;
    }
    nodes.forEach((el) => el.classList.add("will-reveal"));
    const observer = new IntersectionObserver((entries) => {
      entries.forEach((entry) => {
        if (!entry.isIntersecting) return;
        entry.target.classList.add("in");
        observer.unobserve(entry.target);
      });
    }, { threshold: 0.07, rootMargin: "0px 0px -30px 0px" });
    nodes.forEach((el) => observer.observe(el));
  }

  /* ------------------------------------------------------------------ */
  /* Generic filtering                                                  */
  /* ------------------------------------------------------------------ */
  function initFilter(config) {
    const cards = $$(config.card);
    if (!cards.length) return;
    const chips = $$(config.chip);
    const search = config.search ? $(config.search) : null;
    const empty = config.empty ? $(config.empty) : null;
    const count = config.count ? $(config.count) : null;
    let active = "all";

    function apply() {
      const query = normalize(search ? search.value : "");
      let shown = 0;
      cards.forEach((card) => {
        const tags = normalize(card.getAttribute(config.tagAttr) || "");
        const text = normalize(card.textContent);
        const chipOk = active === "all" || tags.split(" ").includes(active);
        const searchOk = !query || query.split(" ").every((word) => text.includes(word));
        const visible = chipOk && searchOk;
        card.hidden = !visible;
        if (visible) shown++;
      });
      if (count) count.textContent = config.countLabel ? config.countLabel(shown) : toFa(shown);
      if (empty) empty.hidden = shown !== 0;
      if (config.sections) {
        $$(config.sections).forEach((section) => {
          section.hidden = !$$(config.card, section).some((card) => !card.hidden);
        });
      }
    }

    chips.forEach((chip) => {
      chip.addEventListener("click", () => {
        active = chip.getAttribute(config.chipAttr) || "all";
        chips.forEach((c) => {
          c.classList.toggle("active", c === chip);
          c.setAttribute("aria-pressed", String(c === chip));
        });
        apply();
      });
    });
    if (search) search.addEventListener("input", apply);
    apply();
  }

  function initFilters() {
    initFilter({
      card: "[data-event-item]", chip: "[data-event-filter]", chipAttr: "data-event-filter",
      tagAttr: "data-status", count: "[data-event-count]",
      countLabel: (n) => toFa(n) + " رویداد", empty: "[data-event-empty]",
      sections: "[data-event-section]"
    });

    initFilter({
      card: "[data-person-card]", chip: "[data-member-filter]", chipAttr: "data-member-filter",
      tagAttr: "data-field", search: "[data-member-search]",
      count: "[data-member-count]", countLabel: (n) => toFa(n) + " نفر",
      empty: "[data-member-empty]"
    });

    initFilter({
      card: "[data-project-card]", chip: "[data-project-filter]", chipAttr: "data-project-filter",
      tagAttr: "data-tags", search: "[data-project-search]",
      count: "[data-project-count]", countLabel: (n) => toFa(n) + " پروژه",
      empty: "[data-project-empty]"
    });

    initFilter({
      card: "[data-article-card]", chip: "[data-article-filter]", chipAttr: "data-article-filter",
      tagAttr: "data-tags", search: "[data-article-search]",
      count: "[data-article-count]", countLabel: (n) => toFa(n) + " مقاله",
      empty: "[data-article-empty]"
    });
  }

  /* ------------------------------------------------------------------ */
  /* Public content pages: tabs, heatmap, reading aids                  */
  /* ------------------------------------------------------------------ */
  function initContentTabs() {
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

  function initContentHeatmaps() {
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

  function initReadProgress() {
    const bar = $("#readProgress i");
    if (!bar) return;
    const update = () => {
      const max = D.documentElement.scrollHeight - window.innerHeight;
      const p = max > 0 ? Math.min(100, Math.max(0, (window.scrollY / max) * 100)) : 0;
      bar.style.width = p + "%";
    };
    window.addEventListener("scroll", update, { passive: true });
    window.addEventListener("resize", update);
    update();
  }

  function initContentToc() {
    const links = $$(".toc-list a[href^='#']");
    if (!links.length) return;
    const headings = links.map((a) => D.getElementById(a.getAttribute("href").slice(1))).filter(Boolean);
    if (!headings.length) return;
    const setActive = (id) => links.forEach((a) => a.classList.toggle("active", a.getAttribute("href") === "#" + id));
    if ("IntersectionObserver" in window) {
      const observer = new IntersectionObserver((entries) => {
        const visible = entries.filter((e) => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        if (visible[0]) setActive(visible[0].target.id);
      }, { rootMargin: "-110px 0px -58% 0px", threshold: 0 });
      headings.forEach((h) => observer.observe(h));
    }
    links.forEach((a) => {
      a.addEventListener("click", (e) => {
        const target = D.getElementById(a.getAttribute("href").slice(1));
        if (!target) return;
        e.preventDefault();
        target.scrollIntoView({ behavior: "smooth", block: "start" });
        history.replaceState(null, "", a.getAttribute("href"));
      });
    });
  }

  function copyText(text, message) {
    const done = () => toast(message || "کپی شد", "copy");
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(done).catch(fallback);
    } else {
      fallback();
    }
    function fallback() {
      const area = D.createElement("textarea");
      area.value = text;
      area.style.position = "fixed";
      area.style.opacity = "0";
      D.body.appendChild(area);
      area.select();
      try { D.execCommand("copy"); done(); } catch (e) { toast("کپی انجام نشد", "alert-circle"); }
      area.remove();
    }
  }

  function initContentActions() {
    $$("[data-copy]").forEach((btn) => {
      btn.addEventListener("click", () => {
        copyText(btn.getAttribute("data-copy"), btn.getAttribute("data-copy-message") || "لینک کپی شد");
        const old = btn.innerHTML;
        btn.classList.add("copied");
        btn.innerHTML = ic("check", "icon-sm");
        setTimeout(() => { btn.innerHTML = old; btn.classList.remove("copied"); }, 1400);
      });
    });
    $$("[data-toast]").forEach((btn) => {
      btn.addEventListener("click", () => toast(btn.getAttribute("data-toast")));
    });
    $$("[data-print]").forEach((btn) => {
      btn.addEventListener("click", () => window.print());
    });
    $$("[data-newsletter]").forEach((form) => {
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        if (!form.reportValidity()) return;
        form.reset();
        toast("در خبرنامه ثبت شد.");
      });
    });
    $$(".faq details, .faq-list details").forEach((details) => {
      details.addEventListener("toggle", () => {
        if (!details.open) return;
        $$(".faq details, .faq-list details").forEach((other) => { if (other !== details) other.open = false; });
      });
    });
  }

  /* ------------------------------------------------------------------ */
  /* Forms & misc                                                       */
  /* ------------------------------------------------------------------ */
  function initForms() {
    $$("[data-site-newsletter]").forEach((form) => {
      form.addEventListener("submit", (e) => {
        e.preventDefault();
        const input = $("input", form);
        if (input && !input.reportValidity()) return;
        form.reset();
        toast("ثبت شد. اولین خبرنامه را برایت می‌فرستیم.");
      });
    });

    $$("[data-site-toast]").forEach((btn) => {
      btn.addEventListener("click", () => toast(btn.getAttribute("data-site-toast")));
    });

    $$(".faq-list details").forEach((details) => {
      details.addEventListener("toggle", () => {
        if (!details.open) return;
        $$(".faq-list details").forEach((other) => { if (other !== details) other.open = false; });
      });
    });
  }

  /* ------------------------------------------------------------------ */
  /* Boot                                                               */
  /* ------------------------------------------------------------------ */
  function boot() {
    renderThemeButtons();
    refreshAuthUI();
    initHeader();
    initCountdowns();
    initReveal();
    initFilters();
    initForms();
    initContentTabs();
    initContentHeatmaps();
    initReadProgress();
    initContentToc();
    initContentActions();

    if (window.DT && DT.hydrateIcons) DT.hydrateIcons(D);

    D.addEventListener("click", (e) => {
      if (e.target.closest("[data-theme-toggle]")) {
        e.preventDefault();
        applyTheme(currentTheme() === "dark" ? "light" : "dark");
        return;
      }
      if (e.target.closest("[data-site-logout]")) {
        e.preventDefault();
        if (auth) auth.logout();
        refreshAuthUI();
        toast("از حساب خارج شدی.", "logout");
        return;
      }
      handleAuthGate(e);
    });

    window.addEventListener("storage", (e) => {
      if (e.key === "dt-session-v1") refreshAuthUI();
    });
  }

  if (D.readyState === "loading") D.addEventListener("DOMContentLoaded", boot);
  else boot();

  window.DT_SITE = { applyTheme, currentTheme, toast, refreshAuthUI };
})();

/* Kerman Developers — UI interactions (theme, header, panel shell).
   Authentication is server-side (Go); this file only handles presentation. */
(function () {
  "use strict";

  const D = document;
  const $ = (s, r) => (r || D).querySelector(s);
  const $$ = (s, r) => Array.from((r || D).querySelectorAll(s));
  const ic = (n, c) => (window.DT ? window.DT.icon(n, c) : "");
  const FA_DIGITS = ["۰", "۱", "۲", "۳", "۴", "۵", "۶", "۷", "۸", "۹"];
  const toFa = (v) => String(v).replace(/\d/g, (d) => FA_DIGITS[+d]).replace(/,/g, "٬");

  /* ---------------- Theme ---------------- */
  const THEMES = ["dark", "light"];
  function currentTheme() {
    const t = D.documentElement.getAttribute("data-theme");
    return THEMES.includes(t) ? t : "dark";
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
  }
  function applyTheme(theme, announce) {
    const next = THEMES.includes(theme) ? theme : "dark";
    D.documentElement.setAttribute("data-theme", next);
    try { localStorage.setItem("dt-theme", next); } catch (e) {}
    const meta = $('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", next === "dark" ? "#090d13" : "#f3f6fa");
    renderThemeButtons();
    if (announce) toast(next === "dark" ? "تم تاریک فعال شد" : "تم روشن فعال شد", "sun");
  }

  /* ---------------- Toast ---------------- */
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

  /* ---------------- Public header & mobile nav ---------------- */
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
        toggle.setAttribute("aria-expanded", String(open));
      });
    }
    if (nav) $$("a", nav).forEach((a) => a.addEventListener("click", close));
    D.addEventListener("keydown", (e) => { if (e.key === "Escape") close(); });
  }

  /* ---------------- Panel sidebar (mobile) ---------------- */
  function sidebar() { return $(".sidebar"); }
  function openSidebar() {
    const sb = sidebar();
    if (sb) sb.classList.add("open");
    const bd = $(".sidebar-backdrop");
    if (bd) bd.classList.add("show");
  }
  function closeSidebar() {
    const sb = sidebar();
    if (sb) sb.classList.remove("open");
    const bd = $(".sidebar-backdrop");
    if (bd) bd.classList.remove("show");
  }

  /* ---------------- Reveal on scroll ---------------- */
  let revealObserver = null;
  function initReveal(scope) {
    const nodes = $$("[data-reveal]", scope || D).filter((el) => !el.classList.contains("will-reveal"));
    if (!nodes.length) return;
    if (!("IntersectionObserver" in window)) {
      nodes.forEach((el) => el.classList.add("in"));
      return;
    }
    if (!revealObserver) {
      revealObserver = new IntersectionObserver((entries) => {
        entries.forEach((entry) => {
          if (!entry.isIntersecting) return;
          entry.target.classList.add("in");
          revealObserver.unobserve(entry.target);
        });
      }, { threshold: 0.07, rootMargin: "0px 0px -30px 0px" });
    }
    nodes.forEach((el) => { el.classList.add("will-reveal"); revealObserver.observe(el); });
  }

  /* ---------------- Countdown ([data-countdown] with [data-cd] parts) ---------------- */
  function initCountdowns(scope) {
    $$("[data-countdown]", scope || D).forEach((el) => {
      if (el._cdStarted) return;
      el._cdStarted = true;
      const tick = () => {
        const now = Date.now();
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
      };
      tick();
      setInterval(tick, 1000);
    });
  }

  /* ---------------- Content helpers (tabs, toc, reading progress) ---------------- */
  function initContentTabs(scope) {
    $$("[data-tabs]", scope || D).forEach((tabScope) => {
      $$("[data-tab]", tabScope).forEach((btn) => {
        btn.addEventListener("click", () => {
          const key = btn.getAttribute("data-tab");
          $$("[data-tab]", tabScope).forEach((b) => {
            b.classList.toggle("active", b === btn);
            b.setAttribute("aria-selected", String(b === btn));
          });
          $$("[data-panel]", tabScope).forEach((p) => {
            const on = p.getAttribute("data-panel") === key;
            p.hidden = !on;
            if (on) p.classList.add("is-shown");
          });
        });
      });
    });
  }

  function initReadProgress() {
    const bar = $("#readProgress i");
    if (!bar || bar._bound) return;
    bar._bound = true;
    const update = () => {
      const max = D.documentElement.scrollHeight - window.innerHeight;
      const p = max > 0 ? Math.min(100, Math.max(0, (window.scrollY / max) * 100)) : 0;
      bar.style.width = p + "%";
    };
    window.addEventListener("scroll", update, { passive: true });
    window.addEventListener("resize", update);
    update();
  }

  function initContentActions(scope) {
    $$("[data-copy]", scope || D).forEach((btn) => {
      if (btn._copyBound) return;
      btn._copyBound = true;
      btn.addEventListener("click", () => {
        const text = btn.getAttribute("data-copy");
        const done = () => toast("لینک کپی شد", "check");
        if (navigator.clipboard && window.isSecureContext) {
          navigator.clipboard.writeText(text).then(done).catch(() => toast("کپی انجام نشد", "alert-circle"));
        } else {
          const area = D.createElement("textarea");
          area.value = text;
          area.style.position = "fixed";
          area.style.opacity = "0";
          D.body.appendChild(area);
          area.select();
          try { D.execCommand("copy"); done(); } catch (e) { toast("کپی انجام نشد", "alert-circle"); }
          area.remove();
        }
      });
    });
    $$("[data-toast]", scope || D).forEach((btn) => {
      if (btn._toastBound) return;
      btn._toastBound = true;
      btn.addEventListener("click", () => toast(btn.getAttribute("data-toast")));
    });
    $$("[data-print]", scope || D).forEach((btn) => {
      if (btn._printBound) return;
      btn._printBound = true;
      btn.addEventListener("click", () => window.print());
    });
    $$(".faq-list details", scope || D).forEach((details) => {
      if (details._faqBound) return;
      details._faqBound = true;
      details.addEventListener("toggle", () => {
        if (!details.open) return;
        $$(".faq-list details").forEach((other) => { if (other !== details) other.open = false; });
      });
    });
  }

  /* ---------------- Auth forms (password visibility) ---------------- */
  function initPasswordToggles(scope) {
    $$("[data-password-toggle]", scope || D).forEach((btn) => {
      if (btn._pwBound) return;
      btn._pwBound = true;
      btn.addEventListener("click", () => {
        const input = D.getElementById(btn.getAttribute("data-password-toggle"));
        if (!input) return;
        const show = input.type === "password";
        input.type = show ? "text" : "password";
        btn.innerHTML = ic(show ? "lock" : "eye");
        btn.setAttribute("aria-label", show ? "پنهان کردن رمز" : "نمایش رمز");
      });
    });
  }

  function hydrate(scope) {
    if (window.DT && DT.hydrateIcons) DT.hydrateIcons(scope || D);
  }

  function syncBodyClass() {
    const shell = $("#shell");
    if (shell && shell.getAttribute("data-body-class")) {
      D.body.className = shell.getAttribute("data-body-class");
    }
    D.body.classList.remove("nav-open");
    closeSidebar();
  }

  function initDynamic(scope) {
    hydrate(scope);
    renderThemeButtons();
    initHeader();
    initReveal(scope);
    initCountdowns(scope);
    initContentTabs(scope);
    initContentActions(scope);
    initPasswordToggles(scope);
    initReadProgress();
  }

  function boot() {
    initDynamic(D);
    const first = $(".auth-form input");
    if (first && window.matchMedia("(min-width: 860px)").matches) first.focus();

    D.addEventListener("click", (e) => {
      if (e.target.closest("[data-theme-toggle]")) {
        e.preventDefault();
        applyTheme(currentTheme() === "dark" ? "light" : "dark", true);
        return;
      }
      if (e.target.closest("[data-sidebar-toggle]")) {
        openSidebar();
        return;
      }
      if (e.target.closest(".sidebar-backdrop")) closeSidebar();
      if (e.target.closest(".sidebar a")) closeSidebar();
    });

    D.addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      closeSidebar();
    });

    // HTMX swaps #shell via outerHTML: re-hydrate icons and shell state.
    D.addEventListener("htmx:afterSettle", (e) => {
      if (e.detail && e.detail.target && e.detail.target.id === "shell") {
        syncBodyClass();
        initDynamic($("#shell") || D);
      }
    });
    D.addEventListener("htmx:load", (e) => {
      if (e.detail && e.detail.elt) hydrate(e.detail.elt);
    });
    // Collapsed sections (e.g. extra projects on a resume) must still print.
    window.addEventListener("beforeprint", () => {
      $$("details[data-print-open]").forEach((d) => { d.open = true; });
    });
  }

  if (D.readyState === "loading") D.addEventListener("DOMContentLoaded", boot);
  else boot();

  window.DT_SITE = { applyTheme, currentTheme, toast };
})();

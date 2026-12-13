/* DevTalks — login / signup page behaviour */
(function () {
  "use strict";

  const D = document;
  const $ = (s, r) => (r || D).querySelector(s);
  const $$ = (s, r) => Array.from((r || D).querySelectorAll(s));
  const auth = window.DT_AUTH;
  const ic = (n, c) => (window.DT ? window.DT.icon(n, c) : "");

  function showError(form, message) {
    const box = $("[data-auth-error]", form);
    if (!box) return;
    box.hidden = false;
    box.innerHTML = ic("alert-circle", "icon-sm") + "<span>" + message + "</span>";
  }

  function clearError(form) {
    const box = $("[data-auth-error]", form);
    if (box) {
      box.hidden = true;
      box.textContent = "";
    }
  }

  function setBusy(form, busy, label) {
    const btn = $('[type="submit"]', form);
    if (!btn) return;
    btn.disabled = busy;
    const text = $("[data-submit-label]", btn);
    if (text) text.textContent = busy ? (label || "لطفاً صبر کن…") : btn.getAttribute("data-idle-label") || "ادامه";
    btn.classList.toggle("is-busy", busy);
  }

  function initPasswordToggles() {
    $$("[data-password-toggle]").forEach((btn) => {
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

  function initNextLinks() {
    if (!auth) return;
    const next = auth.safeNext();
    $$("[data-next-link]").forEach((link) => {
      const base = link.getAttribute("data-next-link") || link.getAttribute("href");
      const url = new URL(base, location.href);
      url.searchParams.set("next", next);
      link.setAttribute("href", url.pathname.split("/").pop() + url.search);
    });
  }

  function initLogin() {
    const form = $("[data-login-form]");
    if (!form || !auth) return;
    setBusy(form, false);
    form.addEventListener("submit", async (e) => {
      e.preventDefault();
      clearError(form);
      const email = $("#loginEmail", form);
      const password = $("#loginPassword", form);
      if (!email || !password) return;
      if (!email.value.trim()) { showError(form, "ایمیل را وارد کن."); email.focus(); return; }
      if (!password.value) { showError(form, "رمز عبور را وارد کن."); password.focus(); return; }
      setBusy(form, true, "در حال ورود…");
      const result = await auth.login(email.value, password.value);
      if (!result.ok) {
        showError(form, result.message);
        setBusy(form, false);
        password.focus();
        return;
      }
      location.replace(auth.safeNext());
    });

    const demoBtn = $("[data-demo-fill]");
    if (demoBtn) {
      demoBtn.addEventListener("click", () => {
        const email = $("#loginEmail", form);
        const password = $("#loginPassword", form);
        if (email) email.value = auth.demo.email;
        if (password) password.value = auth.demo.password;
        clearError(form);
        if (password) password.focus();
      });
    }
  }

  function initSignup() {
    const form = $("[data-signup-form]");
    if (!form || !auth) return;
    setBusy(form, false);
    form.addEventListener("submit", async (e) => {
      e.preventDefault();
      clearError(form);
      const name = $("#signupName", form);
      const email = $("#signupEmail", form);
      const password = $("#signupPassword", form);
      const confirm = $("#signupConfirm", form);
      const terms = $("#signupTerms", form);
      if (!name || !email || !password || !confirm) return;
      if (name.value.trim().length < 3) { showError(form, "نام و نام خانوادگی را کامل بنویس."); name.focus(); return; }
      if (!auth.isEmail(email.value)) { showError(form, "ایمیل را درست وارد کن."); email.focus(); return; }
      if (password.value.length < 6) { showError(form, "رمز عبور باید حداقل ۶ کاراکتر باشد."); password.focus(); return; }
      if (password.value !== confirm.value) { showError(form, "رمز عبور و تکرار آن یکسان نیستند."); confirm.focus(); return; }
      if (terms && !terms.checked) { showError(form, "برای ادامه، قوانین جامعه را بپذیر."); terms.focus(); return; }
      setBusy(form, true, "در حال ساختن حساب…");
      const result = await auth.signup(name.value, email.value, password.value);
      if (!result.ok) {
        showError(form, result.message);
        setBusy(form, false);
        return;
      }
      location.replace(auth.safeNext());
    });
  }

  function boot() {
    initPasswordToggles();
    initNextLinks();
    initLogin();
    initSignup();
    const first = $(".auth-form input");
    if (first && window.matchMedia("(min-width: 860px)").matches) first.focus();
  }

  if (D.readyState === "loading") D.addEventListener("DOMContentLoaded", boot);
  else boot();
})();

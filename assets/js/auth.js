/* DevTalks — lightweight demo authentication (client-side only).
   Accounts live in localStorage. This is a UI prototype, not a security boundary. */
(function () {
  "use strict";

  const USERS_KEY = "dt-users-v1";
  const SESSION_KEY = "dt-session-v1";
  const SESSION_DAYS = 7;
  const DEMO = {
    id: "dt-demo-sara",
    name: "سارا احمدی",
    email: "sara@devtalks.ir",
    password: "devtalks123"
  };

  function readUsers() {
    try {
      const raw = localStorage.getItem(USERS_KEY);
      const parsed = raw ? JSON.parse(raw) : null;
      return parsed && Array.isArray(parsed.users) ? parsed.users : [];
    } catch (e) {
      return [];
    }
  }

  function writeUsers(users) {
    try {
      localStorage.setItem(USERS_KEY, JSON.stringify({ version: 1, users: users }));
    } catch (e) { /* storage may be unavailable */ }
  }

  function readSession() {
    try {
      const raw = localStorage.getItem(SESSION_KEY);
      return raw ? JSON.parse(raw) : null;
    } catch (e) {
      return null;
    }
  }

  function writeSession(session) {
    try {
      if (session) localStorage.setItem(SESSION_KEY, JSON.stringify(session));
      else localStorage.removeItem(SESSION_KEY);
    } catch (e) { /* ignore */ }
  }

  function fallbackHash(text) {
    let h1 = 0x811c9dc5;
    let h2 = 0x1000193;
    for (let i = 0; i < text.length; i++) {
      const c = text.charCodeAt(i);
      h1 = Math.imul(h1 ^ c, 0x01000193) >>> 0;
      h2 = Math.imul(h2 ^ c, 0x85ebca6b) >>> 0;
    }
    return "fb-" + h1.toString(16) + h2.toString(16);
  }

  async function hashPassword(email, password) {
    const text = "devtalks::" + String(email).trim().toLowerCase() + "::" + password;
    if (window.crypto && window.crypto.subtle && window.TextEncoder) {
      try {
        const bytes = new TextEncoder().encode(text);
        const digest = await window.crypto.subtle.digest("SHA-256", bytes);
        return Array.from(new Uint8Array(digest)).map((b) => b.toString(16).padStart(2, "0")).join("");
      } catch (e) { /* fall through */ }
    }
    return fallbackHash(text);
  }

  let seedPromise = null;
  function seedDemo() {
    if (seedPromise) return seedPromise;
    seedPromise = (async function () {
      const users = readUsers();
      if (users.some((u) => u.id === DEMO.id || u.email === DEMO.email)) return;
      users.push({
        id: DEMO.id,
        name: DEMO.name,
        email: DEMO.email,
        passwordHash: await hashPassword(DEMO.email, DEMO.password),
        joinedAt: "2026-01-01T00:00:00.000Z",
        demo: true
      });
      writeUsers(users);
    })();
    return seedPromise;
  }

  function currentUser() {
    const session = readSession();
    if (!session || !session.userId) return null;
    if (session.expiresAt && Date.now() > session.expiresAt) {
      writeSession(null);
      return null;
    }
    return {
      id: session.userId,
      name: session.name || "عضو DevTalks",
      email: session.email || ""
    };
  }

  function createSession(user) {
    const now = Date.now();
    const session = {
      userId: user.id,
      name: user.name,
      email: user.email,
      issuedAt: now,
      expiresAt: now + SESSION_DAYS * 86400000
    };
    writeSession(session);
    return session;
  }

  function normalizeEmail(value) {
    return String(value || "").trim().toLowerCase();
  }

  function isEmail(value) {
    return /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(normalizeEmail(value));
  }

  function displayName(user) {
    return user && user.name ? user.name : "عضو DevTalks";
  }

  function initial(user) {
    const name = displayName(user).trim();
    return name ? name.charAt(0) : "د";
  }

  function safeNext(fallback) {
    const fallbackPath = fallback || "app/index.html";
    let raw = "";
    try { raw = new URLSearchParams(location.search).get("next") || ""; } catch (e) { raw = ""; }
    if (!raw) return fallbackPath;
    let value = raw.trim();
    try { value = decodeURIComponent(value); } catch (e) { /* keep raw */ }
    value = value.replace(/^\/+/, "");
    if (!/^app(\/|$)/.test(value)) return fallbackPath;
    if (value.includes("..") || value.includes("//") || value.includes(":") || value.includes("\\")) return fallbackPath;
    return value || fallbackPath;
  }

  async function login(email, password) {
    await seedDemo();
    const normalized = normalizeEmail(email);
    if (!isEmail(normalized)) return { ok: false, message: "ایمیل را درست وارد کن." };
    if (!password) return { ok: false, message: "رمز عبور را وارد کن." };
    const user = readUsers().find((u) => normalizeEmail(u.email) === normalized);
    if (!user) return { ok: false, message: "حسابی با این ایمیل پیدا نشد. اول ثبت‌نام کن." };
    const hash = await hashPassword(normalized, password);
    if (hash !== user.passwordHash) return { ok: false, message: "رمز عبور درست نیست. دوباره تلاش کن." };
    createSession(user);
    return { ok: true, user: { id: user.id, name: user.name, email: user.email } };
  }

  async function signup(name, email, password) {
    await seedDemo();
    const cleanName = String(name || "").trim().replace(/\s+/g, " ");
    const normalized = normalizeEmail(email);
    if (cleanName.length < 3) return { ok: false, message: "نام و نام خانوادگی را کامل بنویس." };
    if (!isEmail(normalized)) return { ok: false, message: "ایمیل را درست وارد کن." };
    if (String(password || "").length < 6) return { ok: false, message: "رمز عبور باید حداقل ۶ کاراکتر باشد." };
    const users = readUsers();
    if (users.some((u) => normalizeEmail(u.email) === normalized)) {
      return { ok: false, message: "این ایمیل قبلاً ثبت شده است. وارد شو." };
    }
    const user = {
      id: "dt-" + Date.now().toString(36) + "-" + Math.random().toString(36).slice(2, 7),
      name: cleanName,
      email: normalized,
      passwordHash: await hashPassword(normalized, password),
      joinedAt: new Date().toISOString()
    };
    users.push(user);
    writeUsers(users);
    createSession(user);
    return { ok: true, user: { id: user.id, name: user.name, email: user.email } };
  }

  function logout() {
    writeSession(null);
  }

  window.DT_AUTH = {
    currentUser,
    login,
    signup,
    logout,
    isEmail,
    displayName,
    initial,
    safeNext,
    demo: { email: DEMO.email, password: DEMO.password },
    keys: { users: USERS_KEY, session: SESSION_KEY }
  };

  // Auth pages send already-signed-in visitors straight to the app.
  document.addEventListener("DOMContentLoaded", function () {
    if (!document.body || !document.body.hasAttribute("data-auth-page")) return;
    if (currentUser()) location.replace(safeNext());
  });

  seedDemo();
})();

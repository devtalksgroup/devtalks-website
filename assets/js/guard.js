/* DevTalks — app access guard. Every page inside /app loads this in <head>. */
(function () {
  "use strict";
  const auth = window.DT_AUTH;
  if (!auth) return;
  const user = auth.currentUser();
  if (user) {
    document.documentElement.setAttribute("data-auth", "in");
    return;
  }
  const file = (location.pathname.split("/").pop() || "index.html").split("?")[0] || "index.html";
  const next = "app/" + file + location.search + location.hash;
  location.replace("../login.html?next=" + encodeURIComponent(next));
})();

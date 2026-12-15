(() => {
  const safeForm = form => {
    if (form.dataset.fullNavigation === 'true') return false;
    const url = new URL(form.getAttribute('action') || location.href, location.href);
    if (url.origin !== location.origin) return false;
    if (form.enctype === 'multipart/form-data' || form.querySelector('input[type=file]')) return false;
    // Keep sensitive identity flows, external OAuth redirects and logout as native submissions.
    return !/^(?:\/login(?:\/|$)|\/register$|\/logout$|\/auth\/|\/dashboard\/(?:security|communications|github)(?:\/|$))/.test(url.pathname);
  };
  function enhance(root) {
    if (!window.htmx) return;
    const forms = [...root.querySelectorAll('form')];
    if (root instanceof HTMLFormElement) forms.push(root);
    for (const form of forms) {
      if (!safeForm(form) || form.dataset.enhanced === 'true') continue;
      form.dataset.enhanced = 'true';
      form.setAttribute('hx-boost','true');
      form.setAttribute('hx-target','#shell');
      form.setAttribute('hx-select','#shell');
      form.setAttribute('hx-swap','outerHTML');
      form.setAttribute('hx-push-url','true');
      htmx.process(form);
    }
  }
  function notice(message) {
    const node = document.getElementById('request-notice');
    if (!node) return;
    node.textContent = message;
    node.hidden = false;
    clearTimeout(notice.timer);
    notice.timer = setTimeout(() => { node.hidden = true; }, 7000);
  }
  document.addEventListener('DOMContentLoaded', () => enhance(document));
  document.addEventListener('htmx:load', event => enhance(event.detail.elt));
  document.addEventListener('htmx:beforeSwap', event => {
    const xhr = event.detail.xhr;
    if (xhr.status < 400) return;
    const type = xhr.getResponseHeader('Content-Type') || '';
    if (xhr.status < 500 && type.includes('text/html') && /id=["']shell["']/.test(xhr.responseText)) {
      event.detail.shouldSwap = true;
      event.detail.isError = false;
    } else {
      event.detail.shouldSwap = false;
      notice(type.includes('text/plain') && xhr.responseText.length < 400 ? xhr.responseText.trim() : 'درخواست انجام نشد. دوباره تلاش کنید.');
    }
  });
  document.addEventListener('htmx:sendError', () => notice('ارتباط با سرور برقرار نشد.'));
  document.addEventListener('htmx:timeout', () => notice('زمان پاسخ سرور پایان یافت.'));
  document.addEventListener('htmx:afterSettle', event => {
    if (event.detail.target?.id === 'shell') {
      const main = document.getElementById('main');
      if (main) main.focus({preventScroll:true});
    }
  });
})();

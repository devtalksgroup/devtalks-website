(() => {
  let stream = null, frame = 0, running = false;
  function stop() {
    running = false;
    cancelAnimationFrame(frame);
    if (stream) { stream.getTracks().forEach(track => track.stop()); stream = null; }
    document.querySelectorAll('[data-qr-video]').forEach(video => { video.srcObject = null; video.hidden = true; });
  }
  async function start(button) {
    const form = button.closest('form');
    const output = form.querySelector('[data-qr-status]');
    const video = form.querySelector('[data-qr-video]');
    if (!window.BarcodeDetector || !navigator.mediaDevices?.getUserMedia) {
      output.textContent = 'اسکن خودکار در این مرورگر در دسترس نیست؛ کد بلیت را دستی وارد کنید.';
      return;
    }
    stop();
    try {
      const detector = new BarcodeDetector({formats:['qr_code']});
      stream = await navigator.mediaDevices.getUserMedia({video:{facingMode:{ideal:'environment'}},audio:false});
      video.srcObject = stream;
      video.hidden = false;
      await video.play();
      running = true;
      output.textContent = 'کد QR بلیت را مقابل دوربین قرار دهید.';
      const scan = async () => {
        if (!running || !form.isConnected) { stop(); return; }
        try {
          const codes = await detector.detect(video);
          const code = codes.find(x => /^[a-f0-9]{64}$/.test(x.rawValue));
          if (code) {
            form.querySelector('[name="token"]').value = code.rawValue;
            output.textContent = 'کد خوانده شد؛ برای ثبت حضور دکمه تأیید را بزنید.';
            stop();
            return;
          }
        } catch { /* A frame may be unavailable while the camera starts. */ }
        if (running) frame = requestAnimationFrame(scan);
      };
      frame = requestAnimationFrame(scan);
    } catch { stop(); output.textContent = 'دوربین در دسترس نیست؛ کد را دستی وارد کنید.'; }
  }
  document.addEventListener('click', event => {
    const button = event.target.closest('[data-qr-start]');
    if (button) { event.preventDefault(); start(button); }
    if (event.target.closest('[data-qr-stop]')) stop();
  });
  document.addEventListener('htmx:beforeSwap', stop);
  window.addEventListener('pagehide', stop);
})();

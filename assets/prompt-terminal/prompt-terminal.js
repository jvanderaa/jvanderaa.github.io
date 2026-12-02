// prompt-terminal: Copy buttons. One listener for the whole page.
(function () {
  function fallback(text) {
    var ta = document.createElement('textarea');
    ta.value = text; ta.setAttribute('readonly', ''); ta.style.position = 'fixed'; ta.style.opacity = '0';
    document.body.appendChild(ta); ta.select();
    try { document.execCommand('copy'); } catch (e) {}
    document.body.removeChild(ta);
  }
  document.addEventListener('click', function (e) {
    var btn = e.target.closest('[data-prompt-copy]');
    if (!btn) return;
    var box = btn.closest('[data-prompt]');
    var src = box && box.querySelector('[data-prompt-text]');
    if (!src) return;
    var text = src.textContent.trim();
    var done = function () {
      var label = btn.querySelector('[data-label]') || btn;
      var old = label.textContent;
      btn.setAttribute('data-copied', '');
      label.textContent = btn.getAttribute('data-copied-text') || 'Copied';
      setTimeout(function () { btn.removeAttribute('data-copied'); label.textContent = old; }, 1600);
    };
    if (navigator.clipboard && window.isSecureContext) {
      navigator.clipboard.writeText(text).then(done, function () { fallback(text); done(); });
    } else { fallback(text); done(); }
  });
})();

(() => {
  if (!CSS.supports('color', 'light-dark(white, black)')) return;
  const key = 'riverty:theme';
  const meta = document.querySelector('meta[name="color-scheme"]');
  const system = matchMedia('(prefers-color-scheme: dark)');
  let picker;

  function apply(value) {
    const mode = value === 'light' || value === 'dark' ? value : 'system';
    meta.content = mode === 'system' ? 'light dark' : mode;
    if (picker) picker.value = mode;
    for (const source of document.querySelectorAll('.brand source, .logo-preview source')) {
      source.media = mode === 'system' ? system.media : mode === 'dark' ? 'all' : 'not all';
    }
  }

  function restore() {
    try {
      apply(localStorage.getItem(key));
    } catch {
      // Storage may be blocked; keep the current page's selection.
    }
  }

  restore();
  document.addEventListener('DOMContentLoaded', () => {
    picker = document.getElementById('theme');
    apply(meta.content);
    if (!picker) return;
    picker.parentElement.hidden = false;
    const describeSystem = () => {
      picker.options[0].textContent = system.matches ? '기기 설정 (다크)' : '기기 설정 (라이트)';
    };
    describeSystem();
    system.addEventListener('change', describeSystem);
    picker.addEventListener('change', () => {
      apply(picker.value);
      try {
        if (picker.value === 'system') localStorage.removeItem(key);
        else localStorage.setItem(key, picker.value);
      } catch {
        // The selection still works for this page.
      }
    });
  });
  window.addEventListener('storage', event => {
    if (event.key === key || event.key === null) restore();
  });
  window.addEventListener('pageshow', event => {
    if (event.persisted) restore();
  });
})();

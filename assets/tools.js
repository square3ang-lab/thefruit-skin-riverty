(() => {
  const prefs = document.querySelector('#preferences');
  const query = document.querySelector('header #q');
  if (!prefs || !query) return;

  const suggestions = document.createElement('datalist');
  suggestions.id = 'wiki-suggestions';
  query.after(suggestions);
  query.setAttribute('list', suggestions.id);
  let timer, pending;
  function suggest() {
    clearTimeout(timer);
    pending?.abort();
    suggestions.replaceChildren();
    const term = query.value.trim();
    if (!term || !prefs.querySelector('#suggest').checked) return;
    timer = setTimeout(async () => {
      const controller = new AbortController();
      pending = controller;
      try {
        const response = await fetch('/api/suggest?' + new URLSearchParams({q: term}), {signal: controller.signal});
        if (!response.ok) return;
        const [, titles] = await response.json();
        if (!controller.signal.aborted && term === query.value.trim()) {
          suggestions.replaceChildren(...titles.map(title => new Option(title, title)));
        }
      } catch {
        // The search form works independently of suggestions.
      }
    }, 250);
  }
  query.addEventListener('input', suggest);

  const jumps = document.querySelector('.quick-scroll');
  function updateJumps() {
    if (!jumps) return;
    jumps.hidden = !prefs.querySelector('#quick-scroll').checked ||
      document.documentElement.scrollHeight <= innerHeight + 80;
  }
  if (jumps) {
    if (!document.getElementById('wiki-toc')) jumps.firstElementChild.remove();
    document.querySelector('.doc-head')?.after(jumps);
    new ResizeObserver(updateJumps).observe(document.body);
    window.addEventListener('resize', updateJumps);
  }

  const shortcuts = prefs.querySelector('#shortcuts');
  const reset = prefs.querySelector('#reset-search');
  const header = document.querySelector('body > header');
  function updateHeader() {
    const height = header.offsetHeight;
    const fixed = !!prefs.querySelector('#fixed-navbar:checked') && height < innerHeight / 3;
    header.classList.toggle('fixed-navbar', fixed);
    document.documentElement.style.scrollPaddingBlockStart = fixed ? `${height}px` : '';
    document.body.style.setProperty('--navbar-height', fixed ? `${height}px` : '0px');
  }
  function apply(changed) {
    document.body.classList.toggle('large-text', prefs.querySelector('#large-text').checked);
    const hideSidebar = prefs.querySelector('#hide-sidebar').checked;
    const pin = prefs.querySelector('#pin-sidebar');
    pin.disabled = hideSidebar;
    document.body.classList.toggle('hide-sidebar', hideSidebar);
    document.body.classList.toggle('pin-sidebar', !hideSidebar && pin.checked);
    for (const id of ['no-fold-motion', 'table-nowrap', 'hide-images']) {
      document.body.classList.toggle(id, prefs.querySelector(`#${id}`).checked);
    }
    document.body.dataset.strike = prefs.querySelector('#strike').value;
    if (!changed || changed.id === 'unfold') {
      const open = prefs.querySelector('#unfold').checked;
      if (changed || open) {
        for (const fold of document.querySelectorAll('.wiki-article details:not(.wiki-section, .wiki-toc *, .wiki-categories *)')) {
          if (!fold.querySelector(':target')) fold.open = open;
        }
      }
    }
    if (!changed || changed.id === 'category-position') {
      for (const article of document.querySelectorAll('.wiki-article')) {
        article.querySelector(':scope > .category-copy')?.remove();
        const categories = article.querySelector(':scope > .wiki-categories');
        if (!categories) continue;
        const position = prefs.querySelector('#category-position').value;
        if (position === 'top') article.prepend(categories);
        else article.append(categories);
        if (position === 'both') {
          const copy = categories.cloneNode(true);
          copy.classList.add('category-copy');
          copy.setAttribute('aria-label', '상단 분류');
          article.prepend(copy);
        }
      }
    }
    updateHeader();
    if (shortcuts.checked) query.setAttribute('aria-keyshortcuts', '/');
    else query.removeAttribute('aria-keyshortcuts');
    updateJumps();
  }
  for (const input of prefs.querySelectorAll('input, select')) {
    const key = 'riverty.' + input.id;
    try {
      const stored = localStorage.getItem(key);
      if (input.options) {
        if ([...input.options].some(option => option.value === stored)) input.value = stored;
      } else if (stored !== null) input.checked = stored === 'true';
    } catch { /* Storage may be disabled. */ }
    input.addEventListener('change', () => {
      try { localStorage.setItem(key, input.options ? input.value : String(input.checked)); } catch { /* Tab only. */ }
      if (input.id === 'suggest') suggest();
      if (input === reset) rememberSearch();
      apply(input);
    });
  }
  function rememberSearch() {
    try {
      if (reset.checked) sessionStorage.removeItem('riverty.query');
      else sessionStorage.setItem('riverty.query', query.value);
    } catch { /* Storage may be disabled. */ }
  }
  try {
    if (!reset.checked && !query.value) query.value = sessionStorage.getItem('riverty.query') || '';
  } catch { /* Storage may be disabled. */ }
  query.form.addEventListener('submit', rememberSearch);
  document.querySelector('form[action="/member/logout"]')?.addEventListener('submit', () => {
    try { sessionStorage.removeItem('riverty.query'); } catch { /* Storage may be disabled. */ }
  });
  new ResizeObserver(updateHeader).observe(header);
  window.addEventListener('resize', updateHeader);
  apply();
  prefs.hidden = false;

  const text = document.querySelector('#editor textarea[name=text], textarea#proposal');
  const actions = document.querySelector('nav[aria-label="문서 작업"]');
  if (actions && text) {
    const summary = document.getElementById('summary');
    actions.addEventListener('click', event => {
      if (!event.target.closest('a') || event.ctrlKey || event.metaKey || event.shiftKey) return;
      if ((text.value !== text.defaultValue || summary.value !== summary.defaultValue || document.getElementById('preview')) &&
          !confirm('저장하지 않은 편집 내용이 있습니다. 이 페이지를 떠날까요?')) event.preventDefault();
    });
  }
  const formats = [
    ['b', '굵게', "'''", "'''"], ['i', '기울임', "''", "''"],
    ['k', '링크', '[[', ']]'], ['', '각주', '[* ', ']'], ['', '분류', '[[분류:', ']]']
  ];
  function insert([, , left, right]) {
    const start = text.selectionStart;
    const selected = text.value.slice(start, text.selectionEnd);
    text.focus();
    text.setRangeText(left + selected + right);
    text.setSelectionRange(start + left.length, start + left.length + selected.length);
    text.dispatchEvent(new Event('input', {bubbles: true}));
  }
  if (text) {
    const bar = document.createElement('div');
    bar.className = 'edit-formats';
    bar.setAttribute('role', 'group');
    bar.setAttribute('aria-label', '문법 삽입');
    for (const format of formats) {
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = format[1];
      button.addEventListener('click', () => insert(format));
      bar.append(button);
    }
    text.before(bar);
  }
  document.addEventListener('keydown', event => {
    if (!shortcuts.checked || event.defaultPrevented || event.isComposing || event.keyCode === 229 ||
        event.repeat || event.altKey || event.shiftKey) return;
    if (event.ctrlKey || event.metaKey) {
      if (!text || event.target !== text) return;
      const format = formats.find(([key]) => key && key === event.key.toLowerCase());
      if (!format) return;
      event.preventDefault();
      insert(format);
    } else if (event.key === '/' && !event.target.isContentEditable &&
               !event.target.closest('input, textarea, select, dialog, [popover]')) {
      event.preventDefault();
      query.focus();
      query.select();
    }
  });
})();

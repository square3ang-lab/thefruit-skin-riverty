(() => {
  const refs = document.querySelectorAll('.wiki-article sup > a[href^="#fn-"]');
  if (!refs.length || !('popover' in HTMLElement.prototype)) return;

  const preview = document.createElement('span');
  preview.className = 'footnote-preview';
  preview.popover = 'manual';
  preview.setAttribute('role', 'note');
  const jump = document.createElement('a');
  const close = document.createElement('button');
  close.type = 'button';
  close.textContent = '닫기';
  const actions = document.createElement('span');
  actions.className = 'footnote-actions';
  actions.append(jump, close);

  let active, pinned, timer;

  function dismiss(restore = false) {
    clearTimeout(timer);
    if (!active) return;
    if (restore && preview.contains(document.activeElement)) active.focus({ preventScroll: true });
    active.setAttribute('aria-expanded', 'false');
    active = null;
    pinned = false;
    preview.hidePopover();
    preview.remove();
  }

  function leave() {
    clearTimeout(timer);
    timer = setTimeout(() => {
      if (!pinned && !active?.matches(':focus') && !preview.matches(':focus-within')) dismiss();
    }, 200);
  }

  function position() {
    if (!active || preview.classList.contains('touch')) return;
    const r = active.getBoundingClientRect();
    const { clientWidth: w, clientHeight: h } = document.documentElement;
    if (r.bottom < 0 || r.top > h || r.right < 0 || r.left > w || !r.width) return dismiss();
    const x = (r.left + r.right - preview.offsetWidth) / 2;
    const above = r.top - preview.offsetHeight - 5;
    preview.style.left = `${Math.max(8, Math.min(w - preview.offsetWidth - 8, x))}px`;
    preview.style.top = `${above >= 8 ? above : Math.min(r.bottom + 5, h - preview.offsetHeight - 8)}px`;
  }

  for (const ref of refs) {
    // The editor can render both an editing notice and a separate article preview.
    const note = ref.closest('.wiki-article').querySelector(`.wiki-footnotes > li#${CSS.escape(ref.hash.slice(1))}`);
    if (!note) continue;
    ref.setAttribute('aria-expanded', 'false');
    ref.setAttribute('aria-label', `각주 ${ref.textContent}`);

    function show(touch = false) {
      clearTimeout(timer);
      if (active === ref) return;
      dismiss();
      const copy = note.cloneNode(true);
      copy.querySelector(':scope > a:last-child[href^="#fnref-"]')?.remove();
      copy.querySelector(':scope > span:first-child[id^="fn-"]')?.remove();
      for (const node of copy.querySelectorAll('[id]')) node.removeAttribute('id');
      jump.href = ref.hash;
      jump.textContent = `${ref.textContent} 각주로 이동`;
      preview.replaceChildren(...copy.childNodes, actions);
      preview.classList.toggle('touch', touch);
      preview.style.left = preview.style.top = '';
      // Keep the preview's links next in reading and tab order.
      ref.parentElement.after(preview);
      preview.showPopover();
      active = ref;
      ref.setAttribute('aria-expanded', 'true');
      position();
    }

    ref.addEventListener('pointerenter', e => {
      if (e.pointerType === 'mouse' && !pinned && !preview.matches(':focus-within')) show();
    });
    ref.addEventListener('pointerleave', leave);
    ref.addEventListener('focus', () => {
      if (ref.matches(':focus-visible')) show();
    });
    ref.addEventListener('click', e => {
      if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey || e.defaultPrevented) return;
      e.preventDefault();
      if (active === ref && pinned) return dismiss();
      show(e.pointerType === 'touch' || matchMedia('(pointer: coarse)').matches);
      pinned = true;
    });
  }

  close.addEventListener('click', () => dismiss(true));
  preview.addEventListener('pointerenter', () => clearTimeout(timer));
  preview.addEventListener('pointerleave', leave);
  preview.addEventListener('click', e => {
    if (e.target.closest('a')) dismiss();
  });
  function outside(e) {
    if (active && !active.contains(e.target) && !preview.contains(e.target)) dismiss();
  }
  document.addEventListener('pointerdown', outside);
  document.addEventListener('focusin', outside);
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape') dismiss(true);
  });
  window.addEventListener('scroll', position, true);
  window.addEventListener('resize', position);
  window.addEventListener('pagehide', () => dismiss());
})();

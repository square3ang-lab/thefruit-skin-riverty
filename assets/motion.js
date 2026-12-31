// Firefox hides the contents as soon as open is removed, even during a grid transition.
document.addEventListener('click', event => {
  const summary = event.target.closest('.wiki-article details[open] > summary');
  if (!summary || event.defaultPrevented || event.target.closest('a, button, input, select, textarea')) return;
  const fold = summary.parentElement;
  if (!fold.getAnimations) return;
  if (!fold.classList.toggle('fold-closing')) {
    event.preventDefault();
    return;
  }
  const slide = fold.getAnimations().find(a => a.transitionProperty === 'grid-template-rows');
  if (!slide) {
    fold.classList.remove('fold-closing');
    return;
  }
  event.preventDefault();
  // Reversing cancels the slide. Changing motion preferences also cancels it.
  function settle() {
    if (fold.classList.contains('fold-closing') &&
        !fold.getAnimations().some(a => a.transitionProperty === 'grid-template-rows')) {
      fold.open = false;
      fold.classList.remove('fold-closing');
    }
  }
  slide.finished.then(settle, settle);
});

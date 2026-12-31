(() => {
  const box = document.getElementById('draft');
  const login = document.getElementById('draft-login');
  const text = document.getElementById('text');
  const summary = document.getElementById('summary');
  const copy = document.getElementById('draft-copy');
  const key = 'riverty:login-draft';
  const { title, base } = box.dataset;

  function notice(message, value) {
    box.hidden = false;
    box.querySelector('p').textContent = message;
    copy.hidden = copy.labels[0].hidden = value === undefined;
    copy.value = value ?? '';
  }

  if (login) {
    function save(event) {
      try {
        sessionStorage.setItem(key, JSON.stringify({
          title, base, text: text.value, summary: summary.value, until: Date.now() + 600000
        }));
      } catch {
        event.preventDefault();
        notice('브라우저에 초안을 보관할 수 없습니다. 내용을 복사하고 다시 로그인하세요.', text.value);
        copy.focus();
        copy.select();
        login.removeEventListener('click', save);
      }
    }
    login.addEventListener('click', save);
    return;
  }

  try {
    const draft = JSON.parse(sessionStorage.getItem(key));
    if (!draft) return;
    if (Date.now() >= draft.until) {
      sessionStorage.removeItem(key);
      return;
    }
    if (draft.title !== title) return;
    sessionStorage.removeItem(key);
    if (!text || draft.base !== base || text.value !== text.defaultValue || summary.value) {
      notice('문서가 변경되었거나 편집할 수 없습니다. 초안을 복사해 원문과 비교하세요.', draft.text);
      return;
    }
    text.value = draft.text;
    summary.value = draft.summary;
    notice('초안을 불러왔습니다. 내용을 확인한 뒤 저장하세요.');
  } catch {
    notice('초안을 불러올 수 없습니다. 브라우저 저장소 설정을 확인하세요.');
  }
})();

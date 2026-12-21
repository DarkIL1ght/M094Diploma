import { createButton, createInput } from './components.js';
import { createApi } from './api.js';
import { studyPath, withSession } from './study.js';
import { pageLink } from './layout.js';

export function searchPath(value) {
  const query = value.trim();
  const length = Array.from(query).length;
  return length >= 2 && length <= 100 ? '/api/search?q=' + encodeURIComponent(query) : null;
}

export function setupSearch(header) {
  const api = createApi();
  const trigger = createButton('Поиск', { variant: 'ghost', size: 'small' });
  trigger.classList.add('search-trigger');
  trigger.setAttribute('aria-haspopup', 'dialog');
  trigger.setAttribute('aria-keyshortcuts', 'Control+k Meta+k');
  const shortcut = document.createElement('kbd');
  shortcut.textContent = 'Ctrl K';
  trigger.append(shortcut);
  header.insertBefore(trigger, header.querySelector('.account-nav'));

  const dialog = document.createElement('dialog');
  dialog.className = 'search-dialog';
  dialog.setAttribute('aria-label', 'Поиск по урокам');
  const { field, input } = createInput({ label: 'Поиск по урокам', type: 'search', placeholder: 'Название или текст раздела' });
  input.autocomplete = 'off';
  const close = createButton('Закрыть', { variant: 'ghost', size: 'small' });
  const status = document.createElement('p');
  status.setAttribute('role', 'status');
  const results = document.createElement('div');
  results.className = 'search-results';
  dialog.append(field, close, status, results);
  document.body.append(dialog);

  let pending;
  let timer;
  function cancel() {
    clearTimeout(timer);
    pending?.abort();
    results.replaceChildren();
  }

  async function run(path, signal) {
    try {
      const data = await withSession(() => api.request(path, { signal }), signal);
      if (signal.aborted) return;
      status.textContent = data.results.length ? 'Найдено разделов: ' + data.results.length : 'Ничего не найдено';
      for (const result of data.results) {
        const link = pageLink(studyPath(result.subject, result.topic_id, result.section_id), '');
        const topic = document.createElement('small');
        topic.textContent = result.topic_title;
        const title = document.createElement('strong');
        title.textContent = result.title;
        link.append(topic, title, result.snippet);
        results.append(link);
      }
    } catch {
      if (!signal.aborted) status.textContent = 'Ошибка поиска. Повторите запрос.';
    }
  }

  input.oninput = () => {
    cancel();
    const path = searchPath(input.value);
    if (!path) {
      status.textContent = 'Введите от 2 до 100 символов';
      return;
    }
    status.textContent = 'Ищем…';
    pending = new AbortController();
    timer = setTimeout(() => run(path, pending.signal), 250);
  };

  function open() {
    if (header.closest('[hidden]') || document.querySelector('dialog[open]')) return;
    input.value = '';
    dialog.showModal();
    input.focus();
    input.oninput();
  }

  trigger.onclick = open;
  close.onclick = () => dialog.close();
  dialog.onclose = () => {
    if (dialog.open) return;
    cancel();
  };
  document.addEventListener('keydown', event => {
    if (!(event.ctrlKey || event.metaKey) || event.code !== 'KeyK' || header.closest('[hidden]')) return;
    event.preventDefault();
    open();
  });
  dialog.onkeydown = event => {
    if (event.key === 'Escape') {
      event.preventDefault();
      dialog.close();
      return;
    }
    const links = Array.from(results.children);
    if (!links.length || event.altKey || event.metaKey || event.ctrlKey) return;
    if (event.key === 'Enter' && event.target === input) {
      event.preventDefault();
      links[0].click();
    } else if (['ArrowUp', 'ArrowDown'].includes(event.key)) {
      event.preventDefault();
      const index = links.indexOf(event.target);
      const next = event.key === 'ArrowDown' ? index + 1 : index - 1;
      (links[next] ?? input).focus();
    }
  };
  return () => {
    cancel();
    if (dialog.open) dialog.close();
  };
}

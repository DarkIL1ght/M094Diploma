import { createApi } from './api.js';
import { createButton, createModal } from './components.js';
import { pageLink } from './layout.js';
import { questionCard } from './quiz.js';
import { withSession } from './study.js';

const api = createApi();
const attempts = '/api/kt/attempts';
const link = id => '/kt/' + encodeURIComponent(id);
const blocks = {
  algorithms: 'Алгоритмы и структуры данных', databases: 'Базы данных',
  english: 'Иностранный язык', tgo: 'ТГО',
};

function el(tag, text, className) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  if (className) node.className = className;
  return node;
}

function instructions(body, config, direction, signal) {
  for (const [key, track] of Object.entries(config.tracks)) {
    if (direction && key !== direction) continue;
    const panel = el('section', null, 'topic');
    panel.append(el('h2', track.title), el('p', track.tasks + ' заданий · ' + track.minutes +
      ' мин · Порог ' + track.pass + ' из ' + track.max_points));
    for (const id of track.blocks) {
      const block = config.blocks[id];
      panel.append(el('p', block.title + ' · Заданий: ' + block.tasks + ' · Порог: ' + block.threshold));
    }
    if (!direction) panel.append(pageLink('/kt/new/' + encodeURIComponent(key), 'Инструктаж'));
    body.append(panel);
  }
  if (!body.childElementCount) return body.append(el('p', 'Направление не найдено.'));
  if (!direction) return;
  const start = createButton('Начать КТ');
  const feedback = el('p');
  feedback.setAttribute('role', 'status');
  body.append(el('p', 'Время считает сервер. Ответы можно менять до завершения. Поиск и ИИ отключены. ' +
    'Калькулятор разрешён только в отмеченных заданиях. Лимит прослушиваний: ' + config.rules.listen_max_plays + '.'),
    start, feedback);
  start.onclick = async () => {
    start.disabled = true;
    try {
      const data = await withSession(() => api.request(attempts, {
        method: 'POST', json: { track: direction }, signal,
      }), signal);
      if (!signal.aborted) location.assign(link(data.id));
    } catch (error) {
      if (signal.aborted) return;
      if (error.code === 'attempt_active' && error.details?.attempt_id) {
        feedback.replaceChildren(pageLink(link(error.details.attempt_id), 'Продолжить текущую попытку'));
      } else {
        start.disabled = false;
        feedback.textContent = 'Не удалось начать КТ. Попробуйте позже.';
      }
    }
  };
}

export function clockText(seconds) {
  return [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60]
    .map(value => String(value).padStart(2, '0')).join(':');
}

function exam(body, data, path, signal) {
  const resultUrl = link(data.id) + '/result';
  if (data.status !== 'active') return location.replace(resultUrl);
  if (!data.tasks.length) return body.append(el('p', 'В варианте нет заданий.'));
  const clock = el('strong', '', 'exam-clock');
  clock.setAttribute('role', 'timer');
  const finish = createButton('Завершить КТ');
  const confirm = createModal({ title: 'Завершить КТ?', body: 'После завершения изменить ответы будет нельзя.' });
  const bar = el('div', null, 'lesson-bar');
  bar.append(clock, finish);
  const warning = el('p');
  warning.setAttribute('role', 'status');
  const grid = el('div', null, 'exam-grid');
  const status = el('p');
  status.setAttribute('role', 'status');
  const question = el('div');
  const selectionKey = 'kt-position-' + data.id;
  let current;
  try { current = sessionStorage.getItem(selectionKey); } catch { /* Хранилище может быть отключено. */ }
  let deadline;
  let closed = false;
  let busy = false;
  const buttons = new Map();
  function sync(seconds) {
    deadline = window.performance.now() + seconds * 1000;
  }
  function lock(value) {
    busy = value;
    finish.disabled = value;
    for (const button of buttons.values()) button.disabled = value;
    question.inert = value;
  }
  function expire() {
    if (closed || signal.aborted) return;
    closed = true;
    clearInterval(timer);
    lock(true);
    confirm.close();
    location.replace(resultUrl);
  }
  function tick() {
    const seconds = Math.max(0, Math.ceil((deadline - window.performance.now()) / 1000));
    clock.textContent = clockText(seconds);
    const text = seconds <= 60 ? 'Осталась минута или меньше' : seconds <= 600 ? 'Осталось не более 10 минут' : '';
    if (warning.textContent !== text) warning.textContent = text;
    if (!seconds) expire();
  }
  function update(task) {
    const button = buttons.get(task.id);
    button.dataset.answered = task.answered;
    button.textContent = task.position + (task.answered ? '✓' : '') + (task.flagged ? '⚑' : '');
    button.setAttribute('aria-label', 'Задание ' + task.position + (task.answered ? ', ответ есть' : ', без ответа') +
      (task.flagged ? ', вернуться' : ''));
  }

  function render(task, url) {
    const flag = createButton(task.flagged ? 'Снять отметку' : 'Вернуться позже', { variant: 'secondary' });
    const clear = createButton('Снять ответ', { variant: 'ghost' });
    clear.disabled = !task.selected.length;
    const controls = el('div', null, 'lesson-bar');
    controls.append(flag, clear);
    const title = el('h2', 'Задание ' + task.position + ' · ' + (blocks[task.block] ?? task.block));
    title.tabIndex = -1;
    question.replaceChildren(title, questionCard(task, task.selected, selected => save({ selected })), controls);
    if (task.listen) question.prepend(el('p', 'Аудиоплеер пока недоступен.'));
    flag.onclick = () => save({ flagged: !task.flagged });
    clear.onclick = () => save({ selected: [] });

    async function save(json) {
      if (busy || closed) return;
      const focused = document.activeElement;
      const option = focused?.value;
      lock(true);
      status.textContent = 'Сохранение…';
      try {
        const saved = await api.request(url + '/answer', { method: 'PUT', json, signal });
        if (closed || signal.aborted) return;
        update(saved.task);
        sync(saved.remaining_seconds);
        tick();
        task.flagged = saved.task.flagged;
        if (json.selected) task.selected = json.selected;
        status.textContent = 'Сохранено';
      } catch (error) {
        if (['attempt_expired', 'attempt_finished'].includes(error.code)) return expire();
        status.textContent = 'Изменение не сохранено. Повторите после восстановления связи.';
      }
      if (closed || signal.aborted) return;
      lock(false);
      render(task, url);
      const input = Array.from(question.querySelectorAll('input')).find(item => item.value === option);
      (input || question.querySelector('button')).focus({ preventScroll: true });
    }
  }

  async function open(task) {
    if (busy || closed) return;
    lock(true);
    status.textContent = 'Загрузка задания…';
    const url = path + '/tasks/' + encodeURIComponent(task.id);
    try {
      const data = await api.request(url, { signal });
      if (closed || signal.aborted) return;
      render(data, url);
      buttons.get(current)?.removeAttribute('aria-current');
      current = task.id;
      buttons.get(current).setAttribute('aria-current', 'step');
      try { sessionStorage.setItem(selectionKey, current); } catch { /* Сервер хранит ответы. */ }
      status.textContent = '';
    } catch {
      status.textContent = 'Не удалось загрузить задание. Выберите номер ещё раз.';
    }
    if (!closed && !signal.aborted) {
      lock(false);
      if (current === task.id) question.querySelector('h2')?.focus();
    }
  }

  for (const task of data.tasks) {
    const button = el('button');
    button.type = 'button';
    button.onclick = () => open(task);
    grid.append(button);
    buttons.set(task.id, button);
    update(task);
  }
  body.append(bar, warning, el('p', '✓ Ответ есть · ⚑ Вернуться'), grid, status, question, confirm);
  finish.onclick = () => confirm.showModal();
  confirm.onclose = async () => {
    if (signal.aborted || closed || confirm.returnValue !== 'confirm') return;
    lock(true);
    try {
      await api.request(path + '/finish', { method: 'POST', signal });
      expire();
    } catch {
      if (closed || signal.aborted) return;
      lock(false);
      status.textContent = 'Не удалось завершить КТ. Повторите попытку.';
    }
  };
  sync(data.remaining_seconds);
  const timer = setInterval(tick, 1000);
  signal.addEventListener('abort', () => clearInterval(timer), { once: true });
  tick();
  open(data.tasks.find(task => task.id === current) ?? data.tasks[0]);
}

function result(body, data) {
  body.append(el('h2', data.total + ' из ' + data.max_points + (data.passed ? ' · Порог пройден' : ' · Порог не пройден')),
    el('p', 'Проходной балл: ' + data.pass_points));
  if (data.previous_total != null) body.append(el('p', 'Предыдущая попытка: ' + data.previous_total));
  for (const block of data.blocks) {
    body.append(el('p', block.title + ' · ' + block.score + ' из ' + block.max + ' · Порог ' + block.threshold +
      (block.passed ? ' пройден' : ' не пройден'), 'topic'));
  }
  const links = el('div', null, 'lesson-nav');
  links.append(pageLink(link(data.attempt_id) + '/review', 'Разбор'), pageLink('/practice/gaps', 'Слабые темы'),
    pageLink('/kt/new', 'Новая попытка'));
  body.append(links);
}

export function examView(route, params, signal) {
  const page = el('div', null, 'study-page');
  const body = el('div', 'Загрузка…');
  page.append(el('h1', route.title), body);
  if (!route.exam && route.path !== '/kt') page.append(pageLink('/kt', 'К истории КТ'));
  const get = path => withSession(() => api.request(path, { signal }), signal);
  async function load() {
    const path = attempts + '/' + encodeURIComponent(params.attemptId);
    const suffix = route.path.endsWith('/result') ? '/result' : route.path.endsWith('/review') ? '/review' : '';
    const data = await get(params.attemptId ? path + suffix : route.path === '/kt' ? attempts : '/api/kt/config');
    if (signal.aborted) return;
    body.replaceChildren();
    if (route.path === '/kt') {
      body.append(pageLink('/kt/new', 'Новая попытка'));
      if (!data.items.length) body.append(el('p', 'Попыток пока нет.'));
      for (const item of data.items) {
        const label = item.active ? 'Продолжить' : (item.total == null ? 'Итог' : item.total + ' баллов') +
          (item.passed == null ? '' : item.passed ? ' · Порог пройден' : ' · Порог не пройден');
        const row = el('div', null, 'topic');
        row.append(pageLink(link(item.id) + (item.active ? '' : '/result'),
          item.started_at.slice(0, 10) + ' · ' + (item.track === 'profile' ? 'Профильная' : 'Научно-педагогическая') + ' · ' + label));
        body.append(row);
      }
    } else if (!params.attemptId) instructions(body, data, params.direction, signal);
    else if (suffix === '/result') result(body, data);
    else if (suffix === '/review') {
      let block;
      for (const [index, item] of data.items.entries()) {
        if (item.block && item.block !== block) {
          block = item.block;
          body.append(el('h2', blocks[block] ?? block));
        }
        const points = item.points == null ? '' : ' · ' + item.points + ' б.';
        body.append(el(block ? 'h3' : 'h2', 'Задание ' + (item.number ?? index + 1) + points),
          questionCard(item.question, item.selected, null, item));
      }
    } else exam(body, data, path, signal);
  }
  load().catch(error => {
    if (signal.aborted) return;
    body.replaceChildren(el('p', 'Данные КТ недоступны. Попробуйте позже.'));
    if (error.code === 'attempt_not_finished') body.append(pageLink(link(params.attemptId), 'Продолжить'));
    if (route.exam) body.append(pageLink('/kt', 'К истории КТ'));
    if (route.path === '/kt') body.append(pageLink('/kt/new', 'Новая попытка'));
  });
  return page;
}

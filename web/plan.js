import { createApi } from './api.js';
import { createButton } from './components.js';
import { pageLink } from './layout.js';
import { studyPath, withSession } from './study.js';

const api = createApi();

function el(tag, text, className) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  if (className) node.className = className;
  return node;
}

function period(item) {
  const range = item.date === item.end ? item.date : item.date + ' — ' + item.end;
  return (item.estimate ? 'Предварительно · ' : '') + range;
}

function sourceLink(source) {
  const link = el('a', 'Источник');
  try {
    const url = new URL(source);
    if (['https:', 'http:'].includes(url.protocol) && !url.username && !url.password) {
      link.href = url.href;
      link.rel = 'noreferrer';
      return link;
    }
  } catch {
    return el('span', 'Источник недоступен');
  }
  return el('span', 'Источник недоступен');
}

function news(body, data) {
  const next = data.next_kt;
  if (next) {
    const timer = el('section', null, 'lesson-center');
    timer.append(el('h2', next.title), el('p', period(next)),
      el('strong', next.days_left === 0 ? 'Период тестирования' : 'Дней до начала: ' + next.days_left));
    body.append(timer);
  } else body.append(el('p', 'Дата ближайшего КТ пока неизвестна.'));
  body.append(el('h2', 'Ключевые даты'));
  if (!data.dates.length) body.append(el('p', 'Дат пока нет.'));
  for (const item of data.dates) {
    const row = el('section', null, 'topic');
    row.append(el('h3', item.title), el('p', period(item)), sourceLink(item.source));
    body.append(row);
  }
  body.append(el('h2', 'Новости'), el('small', 'Обновлено ' + data.updated));
  if (!data.items.length) body.append(el('p', 'Новостей пока нет.'));
  for (const item of data.items) {
    const card = el('article', null, 'topic');
    card.append(el('h3', item.title), el('small', item.date + ' · ' + item.tag),
      el('p', item.summary), sourceLink(item.source));
    body.append(card);
  }
}

function taskTarget(ref, signal) {
  if (ref?.type === 'kt') return pageLink('/kt', 'К пробному КТ');
  if (ref?.type === 'practice') return pageLink('/practice', 'К практике');
  if (!ref?.id || !['topic', 'section'].includes(ref.type)) return null;
  const open = createButton('Открыть', { variant: 'ghost' });
  open.onclick = async () => {
    open.disabled = true;
    try {
      const item = await api.request('/api/' + ref.type + 's/' + encodeURIComponent(ref.id), { signal });
      if (!signal.aborted) location.assign(ref.type === 'section'
        ? studyPath(item.subject, item.topic_id, item.id)
        : studyPath(item.subject, item.id, item.continue_section_id || item.sections[0].id));
    } catch {
      open.textContent = 'Материал недоступен. Повторить';
      open.disabled = false;
    }
  };
  return open;
}

function plan(body, data, signal) {
  const status = el('p');
  status.setAttribute('role', 'status');
  const schedule = el('fieldset');
  schedule.className = 'question-card';
  schedule.append(el('legend', data.exam_date ? 'Подготовка к КТ' : 'Когда планируете сдавать КТ?'));
  body.replaceChildren(status, schedule);
  async function change(action, focus) {
    schedule.disabled = true;
    status.textContent = 'Сохранение…';
    try {
      await action();
      status.textContent = 'Сохранено';
    } catch {
      status.textContent = 'Не удалось обновить план. Загрузите его повторно.';
    } finally {
      schedule.disabled = false;
      if (!signal.aborted && focus.isConnected) focus.focus({ preventScroll: true });
    }
  }
  if (!data.exam_date) {
    const date = el('input');
    date.type = 'date';
    date.required = true;
    const label = el('label', 'Дата КТ');
    label.append(date);
    const save = createButton('Составить план');
    save.onclick = () => {
      if (!date.reportValidity()) return;
      change(async () => {
        await api.request('/api/me/settings', { method: 'PATCH', json: { exam_date: date.value }, signal });
        const updated = await api.request('/api/plan', { signal });
        if (!signal.aborted) plan(body, updated, signal);
      }, save);
    };
    schedule.append(label, save);
    return;
  }
  schedule.append(el('h2', 'До КТ осталось дней: ' + data.days_left), el('p', 'Дата КТ · ' + data.exam_date));
  if (data.missed_days > 0) {
    const recalc = createButton('Пересчитать план');
    recalc.onclick = () => change(async () => {
      const updated = await api.request('/api/plan/recalculate', { method: 'POST', signal });
      if (!signal.aborted) plan(body, updated, signal);
    }, recalc);
    schedule.append(el('p', 'Пропущено дней: ' + data.missed_days), recalc);
  }
  if (!data.days.length) schedule.append(el('p', 'Пока нет заданий.'));
  for (const day of data.days) {
    schedule.append(el('h3', day.date));
    for (const task of day.tasks) {
      const row = el('div', null, 'lesson-bar');
      const label = el('label');
      const done = el('input');
      done.type = 'checkbox';
      done.checked = task.done;
      done.onchange = () => {
        const requested = done.checked;
        done.checked = task.done;
        change(async () => {
          const saved = await api.request('/api/plan/tasks/' + encodeURIComponent(task.id), {
            method: 'PUT', json: { done: requested }, signal,
          });
          task.done = saved.done;
          done.checked = task.done;
        }, done);
      };
      label.append(done, task.title);
      row.append(label);
      const target = taskTarget(task.ref, signal);
      if (target) row.append(target);
      schedule.append(row);
    }
  }
}

export function planView(route, signal) {
  const page = el('div', null, 'study-page');
  const body = el('div', 'Загрузка…');
  const feed = route.path === '/news';
  page.append(el('h1', route.title), feed ? pageLink('/plan', 'План до КТ') : pageLink('/news', 'Новости и даты'), body);
  withSession(() => api.request('/api' + route.path, { signal }), signal).then(data => {
    if (signal.aborted) return;
    body.replaceChildren();
    if (feed) news(body, data);
    else plan(body, data, signal);
  }).catch(() => {
    if (!signal.aborted) body.textContent = feed ? 'Новости пока недоступны.' : 'План пока недоступен.';
  });
  return page;
}

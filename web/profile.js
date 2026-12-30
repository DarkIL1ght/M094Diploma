import { createApi } from './api.js';
import { pageLink } from './layout.js';
import { studyPath } from './study.js';

const api = createApi();

function el(tag, text, className) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  if (className) node.className = className;
  return node;
}

function bar(label, value, max) {
  const row = el('div', label, 'study-progress');
  if (value != null && max > 0) {
    const progress = el('progress');
    progress.max = max;
    progress.value = value;
    progress.setAttribute('aria-label', label);
    row.append(progress);
  }
  return row;
}

function achievements(body, data) {
  const grid = el('div', null, 'subject-grid');
  if (!data.items.length) grid.append(el('p', 'Достижений пока нет.'));
  for (const item of data.items) {
    const card = el('section', null, 'topic');
    if (item.hidden) card.append(el('h2', '???'), el('p', 'Скрытое достижение'));
    else {
      const { current, target } = item.progress;
      card.append(el('h2', item.title), el('p', item.description),
        el('p', 'Уровень ' + item.level + ' из ' + item.max_level));
      if (item.level < item.max_level) card.append(bar(current + ' из ' + target, current, target));
    }
    grid.append(card);
  }
  body.replaceChildren(grid);
}

function subjects(body, items) {
  const grid = el('div', null, 'subject-grid');
  if (!items.length) grid.append(el('p', 'Предметов пока нет.'));
  for (const item of items) {
    const link = pageLink(studyPath(item.id), item.title);
    link.append(bar('Изучено тем: ' + item.topics_done + ' из ' + item.topics_total, item.topics_done, item.topics_total));
    grid.append(link);
  }
  body.replaceChildren(el('h2', 'Учебный прогресс'), grid);
}

function statistics(body, me, stats, items) {
  const summary = el('section', null, 'topic');
  summary.append(el('h2', 'Уровень ' + me.level + ' · ' + me.xp + ' XP'),
    el('p', 'До следующего уровня: ' + me.xp_to_next + ' XP'),
    el('p', 'Дней подряд: ' + me.streak_days + ' · Рекорд: ' + me.best_streak));
  const charts = el('div', null, 'subject-grid');
  for (const [key, title] of [['xp', 'Опыт, XP'], ['minutes', 'Занятия, мин']]) {
    const panel = el('section', null, 'topic');
    panel.append(el('h2', title));
    const max = Math.max(1, ...stats.days.map(day => day[key]));
    for (const day of stats.days) panel.append(bar(day.date + ' · ' + day[key], day[key], max));
    if (!stats.days.length) panel.append(el('p', 'Пока нет данных.'));
    charts.append(panel);
  }
  const accuracy = el('section', null, 'topic');
  accuracy.append(el('h2', 'Точность по предметам'));
  for (const row of stats.accuracy_by_subject) {
    const title = items.find(item => item.id === row.subject)?.title ?? row.subject;
    const text = row.accuracy == null ? 'нет ответов' : Math.round(row.accuracy * 100) + '% из ' + row.answered;
    accuracy.append(bar(title + ' · ' + text, row.accuracy, 1));
  }
  body.replaceChildren(summary, charts, accuracy);
}

export function profileView(route, signal) {
  const page = el('div', null, 'study-page');
  const body = el('div', 'Загрузка…');
  const title = el('h1', route.title);
  const details = el('div');
  const links = el('div', null, 'lesson-nav');
  page.append(title, links, body, details);
  const awards = route.path === '/me/achievements';
  if (awards) links.append(pageLink('/me', 'К профилю'));
  else links.append(pageLink('/me/achievements', 'Достижения'), pageLink('/settings', 'Настройки и перенос'));
  async function load() {
    const me = await api.getMe({ signal });
    if (signal.aborted) return;
    if (awards) {
      const data = await api.request('/api/achievements', { signal });
      if (!signal.aborted) achievements(body, data);
      return;
    }
    title.textContent = me.display_name || route.title;
    const [progress, stats] = await Promise.allSettled([
      api.listSubjects({ signal }), api.request('/api/me/stats?days=14', { signal }),
    ]);
    if (signal.aborted) return;
    const items = progress.value?.items;
    if (items) subjects(body, items);
    else body.textContent = 'Прогресс временно недоступен.';
    if (stats.value) statistics(details, me, stats.value, items ?? []);
    else details.textContent = 'Статистика и уровни пока недоступны.';
  }
  load().catch(() => {
    if (!signal.aborted) body.textContent = awards ? 'Достижения пока недоступны.' : 'Не удалось загрузить профиль.';
  });
  return page;
}

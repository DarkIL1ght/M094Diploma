import { createApi } from './api.js';
import { createButton, createSkeleton, createToastRegion } from './components.js';
import { pageLink } from './layout.js';
import { renderLesson } from './lesson-markdown.js';
import { mobileLesson } from './mobile-lesson.js';
import { startTest } from './quiz.js';

const api = createApi();
const statusText = { not_started: 'Не начато', in_progress: 'В процессе', done: 'Изучено', gap: 'Нужно повторить' };
let focused = false;

function el(tag, text, className) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  if (className) node.className = className;
  return node;
}

export function studyPath(...parts) {
  return ['/learn', ...parts.map(encodeURIComponent)].join('/');
}

export async function withSession(request, signal) {
  try {
    return await request();
  } catch (error) {
    if (error.status !== 401 || signal.aborted) throw error;
    await api.getMe({ signal });
    signal.throwIfAborted();
    return request();
  }
}

function progress(done, total, label) {
  const row = el('div', null, 'study-progress');
  const bar = el('progress');
  bar.max = total || 1;
  bar.value = done;
  bar.setAttribute('aria-label', label);
  row.append(el('span', label + ' · ' + done + ' из ' + total), bar);
  return row;
}

function subjectList(page, subjects) {
  const list = el('div', null, 'subject-grid');
  for (const subject of subjects) {
    const link = pageLink(studyPath(subject.id), '');
    link.append(el('h2', subject.title), progress(subject.topics_done, subject.topics_total, 'Изучено тем'));
    list.append(link);
  }
  page.append(subjects.length ? list : el('p', 'Предметов пока нет.'));
}

function topicList(page, topics, signal) {
  if (!topics.length) page.append(el('p', 'Тем пока нет.'));
  for (const topic of topics) {
    const details = el('details', null, 'topic');
    const summary = el('summary', topic.title);
    summary.append(el('small', (statusText[topic.status] ?? '') + ' · ' + topic.sections_done + ' из ' + topic.sections_total));
    const content = el('div');
    details.append(summary, content);
    let loaded = false;
    async function load() {
      if (!details.open || loaded) return;
      loaded = true;
      content.replaceChildren(el('p', 'Загрузка разделов…'));
      try {
        const data = await withSession(() => api.request('/api/topics/' + encodeURIComponent(topic.id), { signal }), signal);
        if (signal.aborted) return;
        content.replaceChildren();
        if (!data.sections.length) content.append(el('p', 'Разделов пока нет.'));
        for (const section of data.sections) {
          const link = pageLink(studyPath(topic.subject, topic.id, section.id), section.title);
          if (section.studied) link.append(el('small', 'Изучено'));
          else if (section.id === data.continue_section_id) link.append(el('small', 'Продолжить →'));
          content.append(link);
        }
      } catch {
        if (signal.aborted) return;
        loaded = false;
        const retry = createButton('Повторить');
        retry.onclick = load;
        content.replaceChildren(el('p', 'Не удалось загрузить разделы.'), retry);
      }
    }
    details.addEventListener('toggle', load);
    page.append(details);
  }
}

function lesson(page, section, topic, subjectTitle, signal) {
  page.classList.add('lesson');
  const path = id => studyPath(section.subject, section.topic_id, id);
  const toc = el('details', null, 'lesson-toc');
  toc.open = window.matchMedia('(min-width: 1024px)').matches;
  const summary = el('summary', 'Оглавление');
  const count = el('div');
  toc.append(summary, pageLink(studyPath(section.subject), '← К темам предмета'), el('strong', topic.title), count);
  const links = section.toc.map(item => {
    const link = pageLink(path(item.id), item.title);
    if (item.id === section.id) link.setAttribute('aria-current', 'page');
    toc.append(link);
    return link;
  });
  const center = el('div', null, 'lesson-center');
  const tools = el('aside', null, 'lesson-tools');
  const focus = createButton('', { variant: 'secondary', size: 'small' });
  function setFocus(value) {
    focused = value;
    page.classList.toggle('is-focused', value);
    focus.textContent = value ? 'Выйти из фокуса' : 'Режим фокуса';
    focus.setAttribute('aria-pressed', String(value));
  }
  setFocus(focused);
  focus.onclick = () => setFocus(!focused);
  const index = section.toc.findIndex(item => item.id === section.id);
  const toolbar = el('div', null, 'lesson-bar');
  const breadcrumbs = el('nav', null, 'lesson-breadcrumbs');
  breadcrumbs.setAttribute('aria-label', 'Путь к уроку');
  const trail = el('ol');
  const parts = [pageLink('/learn', 'Учёба')];
  if (subjectTitle) parts.push(pageLink(studyPath(section.subject), subjectTitle));
  parts.push(el('span', topic.title), el('span', section.title));
  for (const part of parts) {
    const crumb = el('li');
    crumb.append(part);
    trail.append(crumb);
  }
  trail.lastElementChild.setAttribute('aria-current', 'page');
  breadcrumbs.append(trail);
  toolbar.append(el('small', 'Раздел ' + (index + 1) + ' из ' + links.length), focus);
  const heading = page.querySelector('h1');
  const restoreFocus = document.activeElement === heading;
  const text = renderLesson(section.body_md);
  if (!text.childElementCount) text.append(el('p', 'Материал раздела пока не опубликован.'));
  const mark = createButton('');
  const message = el('div');
  message.setAttribute('role', 'status');
  const toast = createToastRegion();
  let currentToast;
  function update() {
    mark.textContent = section.studied ? '✓ Изучено' : 'Отметить изученным';
    mark.setAttribute('aria-pressed', String(section.studied));
    mark.title = section.studied ? 'Снять отметку' : '';
    let done = 0;
    section.toc.forEach((item, i) => {
      const checked = item.id === section.id ? section.studied : item.studied;
      links[i].textContent = (checked ? '✓ ' : '') + item.title;
      if (checked) done++;
    });
    count.replaceChildren(progress(done, links.length, 'Изучено'));
  }
  update();
  mark.onclick = async () => {
    mark.disabled = true;
    message.textContent = 'Сохранение…';
    try {
      const result = await api.request('/api/sections/' + encodeURIComponent(section.id) + '/studied', {
        method: 'PUT', json: { studied: !section.studied }, signal,
      });
      if (signal.aborted) return;
      section.studied = result.studied;
      update();
      message.textContent = '';
      currentToast?.remove();
      currentToast = toast.show({
        title: section.studied ? 'Раздел изучен' : 'Отметка снята',
        message: section.title,
        tone: 'success',
      });
    } catch (error) {
      if (!signal.aborted) message.textContent = error.status === 401
        ? 'Сессия истекла. Обновите страницу.' : 'Отметка не сохранена. Повторите попытку.';
    } finally {
      mark.disabled = false;
    }
  };
  tools.append(mark, message, toast.region, startTest('Проверить себя', { mode: 'topic', topic_id: topic.id }, signal));
  const nav = el('nav', null, 'lesson-nav');
  nav.setAttribute('aria-label', 'Навигация по разделам');
  const previous = section.prev_section_id && pageLink(path(section.prev_section_id), '← Назад');
  const next = section.next_section_id && pageLink(path(section.next_section_id), 'Далее →');
  nav.append(previous || pageLink(studyPath(section.subject), 'К темам'), next || pageLink('/learn', 'К предметам'));
  document.addEventListener('keydown', event => {
    if (event.defaultPrevented || event.altKey || event.metaKey || event.ctrlKey || event.shiftKey ||
        event.target.closest('dialog,input,textarea,select,[role="tablist"],[contenteditable]') ||
        document.querySelector('dialog[open]')) return;
    if (event.key === 'Escape') setFocus(false);
    const link = event.key === 'ArrowLeft' ? previous : event.key === 'ArrowRight' ? next : null;
    if (link && !event.repeat) {
      event.preventDefault();
      link.click();
    }
  }, { signal });
  center.append(breadcrumbs, toolbar, heading, text, nav);
  page.replaceChildren(toc, center, tools);
  mobileLesson(page, toc, text, previous, next, signal);
  page.dataset.sectionId = section.id;
  if (restoreFocus) heading.focus({ preventScroll: true });
}

export function studyView(params, signal) {
  const page = el('div', null, 'study-page');
  const heading = el('h1', 'Учёба');
  const message = el('p', 'Загрузка…');
  message.setAttribute('role', 'status');
  page.append(heading, message, createSkeleton());
  if (!params.section) focused = false;
  async function load() {
    const { subject, topic, section } = params;
    if (section) {
      const data = await withSession(() => api.request('/api/sections/' + encodeURIComponent(section), { signal }), signal);
      if (data.topic_id !== topic || data.subject !== subject) throw Object.assign(new Error(), { status: 404 });
      const [detail, subjects] = await Promise.all([
        api.request('/api/topics/' + encodeURIComponent(topic), { signal }),
        api.listSubjects({ signal }).catch(() => null),
      ]);
      if (signal.aborted) return;
      heading.textContent = data.title;
      lesson(page, data, detail, subjects?.items.find(item => item.id === subject)?.title, signal);
    } else {
      const { items } = await withSession(() => api.listSubjects({ signal }), signal);
      if (signal.aborted) return;
      if (subject) {
        const selected = items.find(item => item.id === subject);
        if (!selected) throw Object.assign(new Error(), { status: 404 });
        const topics = await api.listTopics(subject, { signal });
        if (signal.aborted) return;
        heading.textContent = selected.title;
        page.insertBefore(pageLink('/learn', '← Предметы'), heading);
        while (heading.nextSibling) heading.nextSibling.remove();
        topicList(page, topics.items, signal);
      } else {
        heading.textContent = 'Предметы';
        while (heading.nextSibling) heading.nextSibling.remove();
        subjectList(page, items);
      }
    }
    document.title = heading.textContent + ' · ExamPrep';
  }
  load().catch(error => {
    if (signal.aborted) return;
    const missing = error.status === 404;
    heading.textContent = missing ? '404 — материал не найден' : 'Не удалось загрузить материал';
    document.title = heading.textContent + ' · ExamPrep';
    message.textContent = missing ? 'Проверьте адрес или выберите другой раздел.' : 'Проверьте соединение и повторите попытку.';
    page.replaceChildren(heading, message, pageLink('/learn', 'К предметам'));
    if (!missing) page.append(pageLink(location.pathname, 'Повторить'));
  });
  return page;
}

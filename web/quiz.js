import { createApi } from './api.js';
import { createButton, createModal } from './components.js';
import { pageLink } from './layout.js';
import { renderLesson } from './lesson-markdown.js';

const api = createApi();

function node(tag, text) {
  const element = document.createElement(tag);
  if (text != null) element.textContent = text;
  return element;
}

export function startTest(label, options, signal) {
  const box = node('div');
  const start = createButton(label, { variant: 'secondary' });
  const status = node('p');
  status.setAttribute('role', 'status');
  start.onclick = async () => {
    if (start.disabled) return;
    const json = typeof options === 'function' ? options() : options;
    if (!json) return;
    start.disabled = true;
    status.textContent = 'Загрузка…';
    try {
      const attempt = await api.request('/api/tests', { method: 'POST', json, signal });
      if (!signal.aborted) location.assign('/test/' + encodeURIComponent(attempt.id) + (attempt.resumed ? '?resumed=1' : ''));
    } catch (error) {
      if (signal.aborted) return;
      start.disabled = false;
      status.textContent = error.code === 'no_questions' ? 'Нет подходящих вопросов.' : 'Тест сейчас недоступен.';
    }
  };
  box.append(start, status);
  return box;
}

export function answerIds(question, selected, id, checked) {
  if (question.kind === 'single') return checked ? [id] : [];
  const answers = new Set(selected);
  if (checked) answers.add(id);
  else answers.delete(id);
  return [...answers];
}

export function questionCard(question, selected, save, review) {
  const field = node('fieldset');
  field.className = 'question-card';
  field.append(node('legend', question.kind === 'single' ? 'Выберите один ответ' : 'Выберите несколько ответов'));
  if (question.shared_material) field.append(renderLesson(question.shared_material.body_md));
  field.append(renderLesson(question.text_md));
  if (question.code) {
    const pre = node('pre');
    pre.append(node('code', question.code.source));
    field.append(pre);
  }
  for (const option of question.options) {
    const label = node('label');
    const input = node('input');
    input.type = question.kind === 'single' ? 'radio' : 'checkbox';
    input.name = 'answer-' + question.id;
    input.value = option.id;
    input.checked = selected.includes(option.id);
    input.disabled = !!review;
    input.onchange = () => save(answerIds(question, selected, option.id, input.checked));
    label.append(input, renderLesson(option.text_md));
    if (review?.correct.includes(option.id)) label.append(node('strong', 'Верный ответ'));
    else if (review && input.checked) label.append(node('strong', 'Ошибка'));
    field.append(label);
  }
  if (review) field.append(renderLesson(review.explanation_md));
  return field;
}

function activeTest(body, data, path, signal) {
  let index = 0;
  const controls = node('div');
  controls.className = 'lesson-nav';
  const previous = createButton('Назад', { variant: 'secondary' });
  const next = createButton('Далее');
  const clear = createButton('Снять ответ', { variant: 'ghost' });
  const finish = createButton('Завершить тест');
  const status = node('p');
  status.setAttribute('role', 'status');
  const number = node('h2');
  const card = node('div');
  const confirmation = createModal({ title: 'Завершить тест?', body: 'После завершения изменить ответы будет нельзя.' });
  controls.append(previous, next, clear, finish);
  body.append(number, card, status, controls, confirmation);
  function lock() {
    card.querySelector('fieldset').disabled = true;
    for (const button of controls.children) button.disabled = true;
  }
  function show() {
    const question = data.questions[index];
    number.textContent = 'Вопрос ' + (index + 1) + ' из ' + data.questions.length;
    const selected = data.answers[question.id] ?? [];
    async function save(answers) {
      const focused = document.activeElement;
      const focusedOption = focused?.value;
      lock();
      status.textContent = 'Сохранение…';
      try {
        await api.request(path + '/answers/' + encodeURIComponent(question.id), {
          method: 'PUT', json: { selected: answers }, signal,
        });
        data.answers[question.id] = answers;
        status.textContent = 'Ответ сохранён';
      } catch (error) {
        if (error.code === 'attempt_finished' && !signal.aborted) {
          location.replace(path.replace('/api/tests/', '/test/') + '/result');
          return;
        }
        status.textContent = 'Не удалось сохранить ответ. Выберите вариант ещё раз.';
      }
      if (signal.aborted) return;
      show();
      if (focusedOption && document.activeElement === document.body) {
        Array.from(card.querySelectorAll('input')).find(input => input.value === focusedOption)?.focus();
      }
    }
    card.replaceChildren(questionCard(question, selected, save));
    previous.disabled = index === 0;
    next.disabled = index === data.questions.length - 1;
    clear.disabled = !selected.length;
    finish.disabled = false;
    clear.onclick = () => save([]);
  }
  function move(step) {
    index += step;
    status.textContent = '';
    show();
    number.tabIndex = -1;
    number.focus();
  }
  previous.onclick = () => move(-1);
  next.onclick = () => move(1);
  finish.onclick = () => confirmation.showModal();
  confirmation.onclose = async () => {
    if (confirmation.returnValue !== 'confirm' || signal.aborted) return;
    lock();
    try {
      await api.request(path + '/finish', { method: 'POST', signal });
      if (!signal.aborted) location.replace(path.replace('/api/tests/', '/test/') + '/result');
    } catch {
      status.textContent = 'Не удалось завершить тест. Повторите попытку.';
      show();
    }
  };
  show();
}

export function quizView(route, id, signal) {
  const page = node('div');
  page.className = 'study-page';
  const title = node('h1', route.title);
  const body = node('div', 'Загрузка теста…');
  const path = '/api/tests/' + encodeURIComponent(id);
  const link = '/test/' + encodeURIComponent(id);
  page.append(title, body, pageLink('/learn', 'К предметам'));
  async function load() {
    if (route.path.endsWith('/review')) {
      const onlyMistakes = new URLSearchParams(location.search).get('only_mistakes') === 'true';
      const filters = onlyMistakes ? '?only_mistakes=true' : '';
      const { items } = await api.request(path + '/review' + filters, { signal });
      if (signal.aborted) return;
      body.replaceChildren();
      body.append(onlyMistakes ? pageLink(link + '/review', 'Все ответы') :
        pageLink(link + '/review?only_mistakes=true', 'Только ошибки'));
      if (!items.length) body.append(node('p', 'Нет ответов для разбора.'));
      for (const item of items) {
        body.append(node('h2', 'Вопрос ' + item.number + (item.is_correct ? ' · Верно' : ' · Неверно')),
          questionCard(item.question, item.selected, null, item));
      }
      return;
    }
    const data = await api.request(path, { signal });
    if (signal.aborted) return;
    title.textContent = data.title;
    if (data.mode === 'mixed' || data.mode === 'mistakes') {
      const back = page.lastElementChild;
      back.href = '/practice/' + data.mode;
      back.textContent = 'К практике';
    }
    body.replaceChildren();
    if (data.status === 'finished') {
      const result = await api.request(path + '/finish', { method: 'POST', signal });
      if (signal.aborted) return;
      body.append(node('h2', 'Верно ' + result.correct + ' из ' + result.total),
        node('p', 'Время: ' + result.time_seconds + ' с'), pageLink(link + '/review', 'Разбор ответов'));
    } else if (!route.exam) body.append(pageLink(link, 'Продолжить тест'));
    else if (!data.questions.length) body.textContent = 'Нет вопросов для этой темы.';
    else {
      if (new URLSearchParams(location.search).get('resumed') === '1') {
        body.append(node('p', 'Продолжен незавершённый тест.'));
      }
      activeTest(body, data, path, signal);
    }
  }
  load().catch(() => {
    if (!signal.aborted) body.textContent = 'Тест недоступен. Проверьте сессию или повторите попытку позже.';
  });
  return page;
}

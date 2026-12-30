import { createApi } from './api.js';
import { pageLink } from './layout.js';
import { renderLesson } from './lesson-markdown.js';
import { startTest } from './quiz.js';
import { withSession, studyPath } from './study.js';

const api = createApi();

function element(tag, text) {
  const node = document.createElement(tag);
  if (text != null) node.textContent = text;
  return node;
}

function mixed(body, subjects, signal) {
  const fields = element('fieldset');
  fields.className = 'question-card';
  fields.append(element('legend', 'Предметы'));
  const choices = subjects.map(subject => {
    const label = element('label');
    const input = element('input');
    input.type = 'checkbox';
    input.value = subject.id;
    input.checked = true;
    label.append(input, subject.title);
    fields.append(label);
    return input;
  });
  if (!choices.length) return body.append(element('p', 'Предметов пока нет.'));
  const count = element('input');
  count.type = 'number';
  count.min = '1';
  count.max = '50';
  count.required = true;
  count.value = '10';
  const size = element('label', 'Количество вопросов');
  size.append(count);
  const bias = element('input');
  bias.type = 'checkbox';
  const weak = element('label');
  weak.append(bias, 'Больше вопросов из слабых тем');
  fields.append(size, weak);
  body.append(fields, startTest('Начать', () => {
    const ids = choices.filter(input => input.checked).map(input => input.value);
    choices[0].setCustomValidity(ids.length ? '' : 'Выберите хотя бы один предмет');
    if (!choices[0].reportValidity() || !count.reportValidity()) return;
    return { mode: 'mixed', subjects: ids, count: count.valueAsNumber, weak_bias: bias.checked };
  }, signal));
}

function mistakes(body, data, signal) {
  if (!data.total) {
    body.append(element('p', 'Ошибок нет'), pageLink('/practice/mixed', 'Смешанный тест'));
    return;
  }
  body.append(element('p', 'Чтобы убрать вопрос из списка, ответьте верно подряд столько раз: ' + data.required_streak),
    startTest('Решить заново', { mode: 'mistakes' }, signal));
  for (const group of data.groups) {
    body.append(pageLink(studyPath(group.subject), 'Перейти к предмету · ' + group.subject));
    for (const topic of group.topics) {
      body.append(element('h2', topic.title));
      for (const item of topic.questions) {
        const row = element('div');
        row.className = 'topic';
        row.append(renderLesson(item.text_md),
          element('small', 'Ошибок: ' + item.mistakes_count + ' · Верно подряд: ' + item.correct_streak));
        body.append(row);
      }
    }
  }
}

function gaps(body, data, signal) {
  body.append(element('p', 'Повторите темы с точностью ниже ' + Math.round(data.weak_threshold * 100) +
    '%. Для оценки нужно ответов: ' + data.min_answers + '.'));
  if (!data.subjects.some(subject => subject.topics.some(topic => topic.accuracy != null))) {
    body.append(element('p', 'Мало данных. Пройдите тесты по предметам.'));
  }
  for (const subject of data.subjects) {
    body.append(element('h2', subject.title));
    const grid = element('div');
    grid.className = 'subject-grid';
    for (const topic of subject.topics) {
      const tile = element('div');
      tile.className = 'topic';
      tile.append(element('h3', topic.title));
      if (topic.accuracy == null) tile.append(element('p', 'Пока мало ответов'));
      else {
        const meter = element('meter');
        meter.value = topic.accuracy;
        meter.low = data.weak_threshold;
        meter.optimum = 1;
        meter.setAttribute('aria-label', 'Точность по теме ' + topic.title);
        tile.append(meter, element('p', Math.round(topic.accuracy * 100) + '% · Ответов: ' + topic.answered));
        if (topic.accuracy < data.weak_threshold) tile.append(element('strong', 'Нужно повторить'));
      }
      tile.append(startTest('Пройти тест', { mode: 'topic', topic_id: topic.id }, signal));
      grid.append(tile);
    }
    body.append(grid);
  }
}

export function practiceView(route, signal) {
  const page = element('div');
  page.className = 'study-page';
  const status = element('p', 'Загрузка…');
  status.setAttribute('role', 'status');
  const body = element('div');
  page.append(element('h1', route.title), status, body);
  const mode = route.path.split('/')[2];
  if (!mode) {
    body.className = 'subject-grid';
    body.append(pageLink('/practice/mistakes', 'Работа над ошибками'),
      pageLink('/practice/gaps', 'Карта дыр'), pageLink('/practice/mixed', 'Смешанный тест'));
  } else page.append(pageLink('/practice', 'К практике'));
  const path = mode === 'mixed' ? '/api/subjects' : '/api/practice/' + (mode || 'summary');
  withSession(() => api.request(path, { signal }), signal).then(data => {
    if (signal.aborted) return;
    status.textContent = '';
    if (mode === 'mixed') mixed(body, data.items, signal);
    else if (mode === 'mistakes') mistakes(body, data, signal);
    else if (mode === 'gaps') gaps(body, data, signal);
    else {
      body.children[0].append(element('strong', 'Ошибок: ' + data.mistakes_count));
      body.children[1].append(element('strong', 'Слабых тем: ' + data.weak_topics_count));
    }
  }).catch(() => {
    if (!signal.aborted) status.textContent = !mode ? 'Статистика пока недоступна.' : 'Не удалось загрузить данные.';
  });
  return page;
}

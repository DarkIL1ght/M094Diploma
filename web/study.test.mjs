import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseLesson } from './lesson-markdown.js';
import { studyPath, withSession } from './study.js';

test('заголовки, нумерация, таблица и сырой HTML остаются структурой и текстом', () => {
  const blocks = parseLesson('### Тема\n1. Раз\n2. Два\n\n| Тип | Код |\n|---|---|\n| int | 1 |\n\n<img onerror=alert(1)>');
  assert.deepEqual(blocks.map(b => b.type), ['h2', 'ol', 'table', 'p']);
  assert.deepEqual(blocks[2].rows, [['int', '1']]);
  assert.equal(blocks[3].text, '<img onerror=alert(1)>');
});

test('под заголовком урока уровни не пропускаются независимо от разметки раздела', () => {
  const blocks = parseLesson('### A\n##### B\n##### C\n### D\n# E');
  assert.deepEqual(blocks.map(block => block.type), ['h2', 'h3', 'h3', 'h2', 'h2']);
});

test('код объединяется по group из B-01, отдельные примеры остаются раздельными', () => {
  const fence = '```';
  const blocks = parseLesson([fence + 'python group=q', '  print(1)', fence, '', fence + 'cpp group=q',
    'return;', fence, fence + 'sql', 'select 1', fence].join('\n'));
  assert.deepEqual(blocks.map(b => b.examples.length), [2, 1]);
  assert.equal(blocks[0].examples[0].text, '  print(1)');
});

test('идентификаторы кодируются по сегментам', () => {
  assert.equal(studyPath('a', 'b/c', 'd?#'), '/learn/a/b%2Fc/d%3F%23');
});

test('после 401 сессия создаётся только один раз, повторная ошибка передаётся вызывающему коду', async t => {
  let attempts = 0;
  const fetch = t.mock.method(globalThis, 'fetch', async () => Response.json({ created: true }));
  await assert.rejects(withSession(async () => {
    attempts++;
    throw Object.assign(new Error('no_session'), { status: 401 });
  }, new AbortController().signal), /no_session/);
  assert.equal(fetch.mock.callCount(), 1);
  assert.equal(attempts, 2);
});

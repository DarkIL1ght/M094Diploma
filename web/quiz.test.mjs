import { test } from 'node:test';
import assert from 'node:assert/strict';
import { answerIds } from './quiz.js';

test('одиночный ответ заменяется, множественный добавляется и снимается', () => {
  const multiple = { kind: 'multiple' };
  assert.deepEqual(answerIds({ kind: 'single' }, ['a'], 'b', true), ['b']);
  assert.deepEqual(answerIds(multiple, ['a'], 'b', true), ['a', 'b']);
  assert.deepEqual(answerIds(multiple, ['a', 'b'], 'a', false), ['b']);
  assert.deepEqual(answerIds(multiple, ['a'], 'a', true), ['a']);
});

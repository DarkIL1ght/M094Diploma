import { test } from 'node:test';
import assert from 'node:assert/strict';
import { searchPath } from './search.js';

test('поиск учитывает границы B-05 по символам Unicode после trim', () => {
  assert.equal(searchPath('  а '), null);
  assert.equal(searchPath('😀'), null);
  assert.equal(searchPath('я'.repeat(101)), null);
  assert.ok(searchPath('😀'.repeat(100)));
});

test('спецсимволы строки поиска не добавляют параметры', () => {
  assert.equal(searchPath('  c++ &sql  '), '/api/search?q=c%2B%2B%20%26sql');
});

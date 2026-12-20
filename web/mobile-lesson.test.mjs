import { test } from 'node:test';
import assert from 'node:assert/strict';
import { swipeDirection } from './mobile-lesson.js';

test('горизонтальный свайп листает, короткое движение и прокрутка остаются в уроке', () => {
  assert.equal(swipeDirection(75, 20), 'previous');
  assert.equal(swipeDirection(-64, 12), 'next');
  assert.equal(swipeDirection(-63, 0), null);
  assert.equal(swipeDirection(-80, 90), null);
});

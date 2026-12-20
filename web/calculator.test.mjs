import { test } from 'node:test';
import assert from 'node:assert/strict';
import { calculate, createCalculator } from './calculator.js';

test('приоритеты, скобки, правое связывание степени, унарный минус', () => {
  for (const [input, expected] of [
    ['1+2*3', 7], ['(1+2)*3', 9], ['8/4/2', 1], ['-(2+3)', -5], ['5--2', 7],
    ['-2^2', -4], ['(-2)^2', 4], ['2^-2', 0.25], ['2^3^2', 512], ['.5+1,5', 2],
  ]) assert.equal(calculate(input), expected, input);
});

test('отклоняет некорректные выражения, бесконечность и деление на ноль', () => {
  for (const input of ['', '()', '2(', '3+', '4)', '1 2', '1.2.3', '2(3)', '1a', 'alert(1)', '1/0', '1/(2-2)', '2^1024', '1'.repeat(257)]) {
    assert.throws(() => calculate(input), Error, input);
  }
});

test('калькулятор требует разрешения сервера для конкретного задания', () => {
  assert.equal(createCalculator({}), null);
  assert.equal(createCalculator({ calculator_allowed: false }), null);
});

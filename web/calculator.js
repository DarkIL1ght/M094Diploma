import { createButton, createInput } from './components.js';

const priority = { '+': 1, '-': 1, '*': 2, '/': 2, negate: 3, '^': 4 };
const invalid = () => new SyntaxError('Проверьте числа, знаки и скобки.');

export function calculate(expression) {
  if (expression.length > 256) throw new RangeError('Максимум 256 символов.');
  const tokens = expression.replaceAll(',', '.').match(/\d+(?:\.\d+)?|\.\d+|[^\s]/gu) ?? [];
  const values = [];
  const operators = [];
  let needsValue = true;

  function reduce() {
    const op = operators.pop();
    if (op === '(') throw invalid();
    const right = values.pop();
    if (op === 'negate') {
      values.push(-right);
      return;
    }
    const left = values.pop();
    if (op === '/' && right === 0) throw new RangeError('Нельзя делить на ноль.');
    let result;
    switch (op) {
      case '+': result = left + right; break;
      case '-': result = left - right; break;
      case '*': result = left * right; break;
      case '/': result = left / right; break;
      case '^': result = left ** right; break;
      default: throw invalid();
    }
    if (!Number.isFinite(result)) throw new RangeError('Результат вне допустимого диапазона.');
    values.push(result);
  }

  for (const token of tokens) {
    if (needsValue) {
      if (token === '(') operators.push(token);
      else if (token === '-') operators.push('negate');
      else if (Number.isFinite(Number(token))) {
        values.push(Number(token));
        needsValue = false;
      } else throw invalid();
    } else if (token === ')') {
      while (operators.length && operators.at(-1) !== '(') reduce();
      if (operators.pop() !== '(') throw invalid();
    } else if (Object.hasOwn(priority, token)) {
      while (operators.length) {
        const top = operators.at(-1);
        if (top === '(' || priority[top] < priority[token] ||
            (token === '^' && top === '^')) break;
        reduce();
      }
      operators.push(token);
      needsValue = true;
    } else throw invalid();
  }
  if (needsValue) throw invalid();
  while (operators.length) reduce();
  return values[0];
}

export function createCalculator(task) {
  if (task.calculator_allowed !== true) return null;
  const container = document.createElement('div');
  const dialog = document.createElement('dialog');
  dialog.className = 'ui-modal';
  dialog.setAttribute('aria-label', 'Калькулятор');
  const open = createButton('Калькулятор');
  const close = createButton('Закрыть', { variant: 'secondary' });
  const { field, input } = createInput({ label: 'Выражение', placeholder: 'Например, (2 + 3) * 4' });
  input.maxLength = 256;
  const result = document.createElement('output');
  result.htmlFor.add(input.id);
  const keys = document.createElement('div');
  keys.className = 'calculator-keys';
  function solve() {
    try {
      result.value = '= ' + Number(calculate(input.value).toPrecision(14));
    } catch (error) {
      result.value = error.message;
    }
  }
  input.oninput = () => { result.value = ''; };
  input.onkeydown = event => {
    if (event.key === 'Enter') solve();
  };
  for (const key of ['(', ')', '⌫', 'C', '7', '8', '9', '/', '4', '5', '6', '*', '1', '2', '3', '-', '0', '.', '^', '+', '=']) {
    const button = createButton(key, { variant: key === '=' ? 'primary' : 'secondary' });
    if (key === '⌫' || key === 'C') button.setAttribute('aria-label', key === 'C' ? 'Очистить' : 'Удалить символ');
    button.onclick = () => {
      if (key === '=') return solve();
      result.value = '';
      if (key === 'C') input.value = '';
      else if (key === '⌫') input.value = input.value.slice(0, -1);
      else if (input.value.length < input.maxLength) input.value += key;
    };
    keys.append(button);
  }
  open.onclick = () => {
    dialog.showModal();
    input.focus();
  };
  close.onclick = () => dialog.close();
  dialog.append(field, result, keys, close);
  container.append(open, dialog);
  return container;
}

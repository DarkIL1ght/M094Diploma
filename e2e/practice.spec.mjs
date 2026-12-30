import { test, expect } from '@playwright/test';
import { readFileSync } from 'node:fs';

test('карта отличает неизвестную точность от нулевой', async ({ page }) => {
  await page.route('**/api/practice/gaps', route => route.fulfill({ json: {
    weak_threshold: 0.5, min_answers: 5,
    subjects: [{ title: 'Алгоритмы', subject: 'algorithms', topics: [
      { id: 'a', title: 'Графы', answered: 5, accuracy: 0 },
      { id: 'b', title: 'Стек', answered: 0, accuracy: null },
    ] }],
  } }));
  await page.goto('/practice/gaps');
  await expect(page.getByText('Нужно повторить')).toHaveCount(1);
  await expect(page.getByText('Пока мало ответов')).toBeVisible();
});

test('смешанный тест, ошибки и карта пробелов работают через B-07', async ({ page }) => {
  const requests = [];
  page.on('request', request => {
    if (new URL(request.url()).pathname === '/api/tests' && request.method() === 'POST') {
      requests.push(request.postDataJSON());
    }
  });
  await page.goto('/practice/mistakes');
  await expect(page.getByText('Ошибок нет')).toBeVisible();
  await page.goto('/practice/gaps');
  await expect(page.getByText(/Мало данных/)).toBeVisible();
  await page.goto('/practice/mixed');
  const count = page.getByRole('spinbutton');
  await count.fill('51');
  await page.getByText('Начать', { exact: true }).click();
  await count.fill('5');
  await page.getByLabel('Больше вопросов').check();
  await page.getByText('Начать', { exact: true }).click();
  await expect(page.getByText('Вопрос 1 из 5')).toBeVisible();
  expect(requests).toEqual([{ mode: 'mixed', count: 5, weak_bias: true, subjects: expect.any(Array) }]);
  const id = new URL(page.url()).pathname.split('/').at(-1);
  const attempt = await (await page.request.get('/api/tests/' + id)).json();
  const question = attempt.questions[0];
  const seed = JSON.parse(readFileSync(new URL('../content/seed/' + question.subject + '/questions.json', import.meta.url), 'utf8'));
  const options = seed.find(item => item.ext_id === question.id).options;
  const wrong = question.options.findIndex(option => options.some(item => item.ext_id === option.id && !item.is_correct));
  expect(wrong).toBeGreaterThanOrEqual(0);
  await page.locator('.question-card input').nth(wrong).check();
  await expect(page.getByText('Ответ сохранён')).toBeVisible();
  await page.getByRole('button', { name: 'Завершить тест' }).click();
  await page.getByRole('button', { name: 'Подтвердить' }).click();
  await expect(page.getByText('Верно 0 из 5')).toBeVisible();
  await page.getByRole('link', { name: 'К практике' }).click();
  await page.getByRole('link', { name: 'К практике' }).click();
  await expect(page.getByText(/Ошибок: [1-9]/)).toBeVisible();
  await page.getByRole('link', { name: /Работа над ошибками/ }).click();
  await page.getByRole('button', { name: 'Решить заново' }).click();
  await expect(page.locator('.question-card input').first()).toBeVisible();
  expect(requests.at(-1)).toEqual({ mode: 'mistakes' });
});

test('409 без подходящих вопросов позволяет повторить попытку', async ({ page }) => {
  await page.route('**/api/tests', route => route.fulfill({ status: 409, json: { code: 'no_questions' } }));
  await page.goto('/practice/mixed');
  const start = page.getByRole('button', { name: 'Начать', exact: true });
  await start.click();
  await expect(page.getByText('Нет подходящих вопросов.')).toBeVisible();
  await expect(start).toBeEnabled();
});

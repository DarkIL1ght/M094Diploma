import { test, expect } from '@playwright/test';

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

test('смешанный тест проверяет число вопросов и передаёт настройки', async ({ page }) => {
  const requests = [];
  await page.route('**/api/tests', route => {
    requests.push(route.request().postDataJSON());
    return route.fulfill({ status: 400, json: { code: 'no_questions' } });
  });
  await page.goto('/practice/mixed');
  const count = page.getByRole('spinbutton');
  await count.fill('51');
  await page.getByText('Начать', { exact: true }).click();
  await count.fill('5');
  await page.getByLabel('Больше вопросов').check();
  await page.getByText('Начать', { exact: true }).click();
  await expect(page.getByText('Нет подходящих вопросов.')).toBeVisible();
  expect(requests).toEqual([{ mode: 'mixed', count: 5, weak_bias: true, subjects: expect.any(Array) }]);
});

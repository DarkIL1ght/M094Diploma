import { test, expect } from '@playwright/test';

test('тест по теме сохраняет выбор и открывает разбор', async ({ page }) => {
  test.skip(process.env.M094_QUIZ !== '1', 'Для сценария нужен сервер B-06');
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  await page.getByText('Проверить себя').click();
  const first = page.locator('.question-card input').first();
  await first.check();
  await expect(page.getByText('Ответ сохранён')).toBeVisible();
  await page.reload();
  await expect(first).toBeChecked();
  await page.getByRole('button', { name: 'Завершить тест' }).click();
  await page.getByRole('button', { name: 'Подтвердить' }).click();
  await page.getByRole('link', { name: 'Разбор ответов' }).click();
  await expect(page.locator('.question-card').first()).toBeVisible();
});

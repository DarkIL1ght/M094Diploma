import { test, expect } from '@playwright/test';

test('тест по теме сохраняет выбор и открывает разбор', async ({ page }) => {
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  await page.getByText('Проверить себя').click();
  const first = page.locator('.question-card input').first();
  await first.check();
  await expect(page.getByText('Ответ сохранён')).toBeVisible();
  await page.reload();
  await expect(first).toBeChecked();
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  await page.getByText('Проверить себя').click();
  await expect(page.getByText('Продолжен незавершённый тест.')).toBeVisible();
  await expect(first).toBeChecked();
  await page.getByRole('button', { name: 'Снять ответ' }).click();
  await expect(page.getByText('Ответ сохранён')).toBeVisible();
  await page.reload();
  await expect(first).not.toBeChecked();
  await page.getByRole('button', { name: 'Завершить тест' }).click();
  await page.getByRole('button', { name: 'Подтвердить' }).click();
  await page.getByRole('link', { name: 'Разбор ответов' }).click();
  await expect(page.locator('.question-card').first()).toBeVisible();
  const filtered = page.waitForResponse(response => response.url().includes('/review?only_mistakes=true') &&
    response.request().resourceType() === 'fetch' && response.ok());
  await page.getByRole('link', { name: 'Только ошибки' }).click();
  await filtered;
  await expect(page.getByRole('link', { name: 'Все ответы' })).toBeVisible();
});

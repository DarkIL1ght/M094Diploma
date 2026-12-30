import { test, expect } from '@playwright/test';

test('прогресс доступен без сервиса статистики', async ({ page }) => {
  await page.route('**/api/me/stats*', route => route.fulfill({ status: 404 }));
  await page.goto('/me');
  await expect(page.getByRole('progressbar').first()).toBeVisible();
  await expect(page.getByText('Статистика и уровни пока недоступны.')).toBeVisible();
  await expect(page.locator('main')).not.toContainText('XP');
});

test('графики отличают отсутствие ответов от нулевой точности, скрытые награды не раскрываются', async ({ page }) => {
  await page.route('**/api/me/stats*', route => route.fulfill({ json: {
    days: [{ date: '2026-12-10', xp: 0, minutes: 5 }],
    accuracy_by_subject: [
      { subject: 'databases', accuracy: null, answered: 0 },
      { subject: 'algorithms', accuracy: 0, answered: 2 },
    ],
  } }));
  await page.route('**/api/achievements', route => route.fulfill({ json: {
    items: [{ id: 'hidden', hidden: true, title: 'Скрытая награда', level: 0, max_level: 5, progress: { current: 1, target: 5 } }],
  } }));
  await page.goto('/me');
  await expect(page.getByText(/нет ответов/)).toBeVisible();
  await expect(page.getByText(/0% из 2/)).toBeVisible();
  await page.locator('main').getByText('Достижения', { exact: true }).click();
  await expect(page.getByText('Скрытое достижение')).toBeVisible();
  await expect(page.locator('main')).not.toContainText('Скрытая награда');
});

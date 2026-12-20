import { test, expect } from '@playwright/test';

test('план сохраняет только дату, не отмечает задачу при ошибке и принимает ответ API', async ({ page }) => {
  let date = null;
  let fail = true;
  const task = { id: '1', kind: 'lesson', title: 'Прочитать раздел', done: false };
  await page.route('**/api/plan', route => route.fulfill({ json: {
    exam_date: date, days_left: date ? 30 : null, missed_days: 0,
    days: date ? [{ date: '2027-01-02', tasks: [task] }] : [],
  } }));
  await page.route('**/api/me/settings', route => {
    expect(route.request().method()).toBe('PATCH');
    expect(route.request().postDataJSON()).toEqual({ exam_date: '2027-02-01' });
    date = '2027-02-01';
    return route.fulfill({ json: { exam_date: date } });
  });
  await page.route('**/api/plan/tasks/1', route => {
    expect(route.request().method()).toBe('PUT');
    if (fail) return route.fulfill({ status: 500 });
    return route.fulfill({ json: { ...task, done: route.request().postDataJSON().done } });
  });
  await page.goto('/plan');
  await page.getByLabel('Дата КТ').fill('2027-02-01');
  await page.getByText('Составить план').click();
  const check = page.getByLabel(task.title);
  await check.click();
  await expect(page.getByText(/Не удалось обновить/)).toBeVisible();
  await expect(check).not.toBeChecked();
  fail = false;
  await check.click();
  await expect(check).toBeChecked();
});

test('предварительные даты помечены, небезопасные ссылки и HTML не активны', async ({ page }) => {
  await page.route('**/api/news', route => route.fulfill({ json: {
    updated: '2027-01-01', dates: [],
    next_kt: { title: 'Пример', date: '2027-01-02', end: '2027-01-05', days_left: 1, estimate: true },
    items: [{ date: '2027-01-01', tag: 'Пример', title: '<b>Важно</b>', summary: 'Тест', source: 'javascript:alert(1)' }],
  } }));
  await page.goto('/news');
  await expect(page.getByText(/Предварительно/)).toBeVisible();
  await expect(page.locator('article')).toContainText('<b>Важно</b>');
  await expect(page.locator('article a, article b')).toHaveCount(0);
});

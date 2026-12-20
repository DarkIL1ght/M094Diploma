import { test, expect } from '@playwright/test';
import { readFileSync } from 'node:fs';

const config = JSON.parse(readFileSync(new URL('../content/exam_config.json', import.meta.url), 'utf8'));

test('КТ по контракту: выбор, сетка, восстановление, подтверждение и результат', async ({ page }) => {
  const tasks = [1, 2].map(position => ({
    position, block: 'algorithms', id: 'task-' + position, answered: false, flagged: false,
  }));
  const answers = {};
  await page.route('**/api/kt/config', route => route.fulfill({ json: config }));
  await page.route('**/api/kt/attempts**', route => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    if (path.endsWith('/attempts')) {
      expect(req.postDataJSON()).toEqual({ track: 'profile' });
      return route.fulfill({ status: 201, json: { id: 'demo' } });
    }
    if (path.endsWith('/demo')) return route.fulfill({ json: { id: 'demo', status: 'active', remaining_seconds: 90, tasks } });
    if (path.endsWith('/result') || path.endsWith('/finish')) {
      return route.fulfill({ json: { attempt_id: 'demo', passed: true, total: 45, max_points: 70, pass_points: 30, blocks: [] } });
    }
    const task = tasks.find(item => path.includes('/tasks/' + item.id));
    if (!task) return route.abort();
    if (path.endsWith('/answer')) {
      const { selected, flagged } = req.postDataJSON();
      if (selected) {
        answers[task.id] = selected;
        task.answered = !!selected.length;
      }
      if (flagged != null) task.flagged = flagged;
      return route.fulfill({ json: { task, remaining_seconds: 50 } });
    }
    return route.fulfill({ json: {
      ...task, id: 'q-' + task.position, selected: answers[task.id] ?? [], kind: 'single', text_md: 'Вопрос ' + task.position,
      options: [{ id: 'a', text_md: 'Первый' }, { id: 'b', text_md: 'Второй' }],
    } });
  });
  await page.goto('/kt/new/profile');
  await page.getByText('Начать КТ').click();
  await page.getByRole('button', { name: 'Задание 2' }).click();
  await expect(page.getByText('Вопрос 2')).toBeVisible();
  await page.getByLabel('Первый').check();
  await expect(page.getByText('Осталась минута или меньше')).toBeVisible();
  await page.getByLabel('Второй').check();
  await page.getByText('Вернуться позже').click();
  await expect(page.getByText('Снять отметку')).toBeVisible();
  await page.reload();
  await expect(page.getByText('Вопрос 2')).toBeVisible();
  await expect(page.getByLabel('Второй')).toBeChecked();
  await expect(page.getByText('Снять отметку')).toBeVisible();
  await page.getByText('Завершить КТ', { exact: true }).click();
  await page.getByText('Подтвердить').click();
  await expect(page.getByText('45 из 70 · Порог пройден')).toBeVisible();
});

test('КТ не принимает ответы при нулевом остатке времени', async ({ page }) => {
  await page.route('**/api/kt/attempts/expired', route => route.fulfill({ json: {
    id: 'expired', status: 'active', remaining_seconds: 0,
    tasks: [{ id: 't', block: 'english', position: 1, flagged: false, answered: false }],
  } }));
  await page.goto('/kt/expired');
  await expect(page).toHaveURL(/expired\/result$/);
  await expect(page.locator('.question-card')).toHaveCount(0);
});

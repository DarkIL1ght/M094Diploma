import { test, expect } from '@playwright/test';

test('урок, сохранение прогресса и фокус', async ({ page }) => {
  await page.goto('/learn');
  const subject = page.locator('main a[href="/learn/algorithms"]');
  const subjectTitle = await subject.getByRole('heading').innerText();
  await subject.click();
  await page.locator('.topic summary').first().click();
  await page.locator('.topic a').first().click();
  await expect(page.locator('article')).toBeVisible();
  const trail = page.getByRole('navigation', { name: 'Путь к уроку' });
  await expect(trail.getByRole('link', { name: subjectTitle })).toHaveAttribute('href', '/learn/algorithms');
  await expect(trail.locator('li').last()).toHaveAttribute('aria-current', 'page');
  await expect(trail.locator('li').last()).toHaveText(await page.locator('main h1').innerText());
  const mark = page.locator('.lesson-tools button').first();
  await mark.click();
  await expect(mark).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByRole('button', { name: 'Закрыть уведомление «Раздел изучен»' })).toBeVisible();
  await page.reload();
  await expect(mark).toHaveAttribute('aria-pressed', 'true');
  await mark.click();
  await expect(mark).toHaveAttribute('aria-pressed', 'false');
  await page.getByRole('button', { name: 'Закрыть уведомление «Отметка снята»' }).click();
  await page.getByRole('button', { name: 'Режим фокуса' }).click();
  await expect(trail).toBeHidden();
  const initial = page.url();
  await page.keyboard.press('ArrowRight');
  await expect(page).not.toHaveURL(initial);
  await expect(page.locator('.is-focused article')).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(mark).toBeVisible();
  await expect(trail).toBeVisible();
});

test('поиск с клавиатуры и переход к разделу', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: /Поиск/ }).focus();
  await page.keyboard.press('Control+k');
  const input = page.getByRole('searchbox');
  await input.fill('сортировка');
  const result = page.locator('.search-results a').first();
  await expect(result).toBeVisible();
  const href = await result.getAttribute('href');
  await input.press('ArrowDown');
  await expect(result).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(href);
  await expect(page.locator('article')).toBeVisible();
});

test('Escape закрывает заполненный поиск и восстанавливает фокус', async ({ page }) => {
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  const trigger = page.getByRole('button', { name: /Поиск/ });
  await trigger.focus();
  await page.keyboard.press('Control+k');
  const field = page.getByRole('searchbox');
  await field.fill('сортировка');
  await expect(page.locator('.search-results a').first()).toBeVisible();
  await field.press('Escape');
  await expect(field).toBeHidden();
  await expect(trigger).toBeFocused();
  await page.keyboard.press('ArrowRight');
  await expect(page).toHaveURL(/alg-1-s2$/);
});

test('мобильное оглавление, нижняя навигация и возврат фокуса', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  await expect(page.getByRole('navigation', { name: 'Путь к уроку' })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await page.getByRole('button', { name: 'Оглавление' }).click();
  await page.getByRole('dialog').getByRole('link').last().click();
  await expect(page.locator('article')).toBeVisible();
  await expect(page.getByRole('dialog')).toBeHidden();
  await page.getByRole('navigation', { name: 'Нижние вкладки' }).getByText('Главная').click();
  await page.getByRole('button', { name: /Меню/ }).click();
  await page.keyboard.press('Escape');
  await expect(page.locator('.menu-open')).toBeFocused();
});

test('в экзаменационном режиме поиск и основное меню недоступны', async ({ page }) => {
  await page.goto('/kt/example');
  await expect(page.locator('.exam-layout')).toBeVisible();
  await page.keyboard.press('Control+k');
  await expect(page.locator('.search-dialog')).toBeHidden();
  await expect(page.locator('.site-header')).toBeHidden();
});

test('разметка урока не исполняет HTML, вкладки меняют язык', async ({ page }) => {
  const fence = '```';
  await page.route('**/api/sections/alg-1-s1', async route => {
    const response = await route.fetch();
    if (response.status() !== 200) return route.fulfill({ response });
    const json = await response.json();
    json.body_md = ['<img src=x onerror="alert(1)">', fence + 'python group=a', 'print(1)', fence,
      fence + 'cpp group=a', 'cout << 1;', fence].join('\n');
    await route.fulfill({ response, json });
  });
  await page.goto('/learn/algorithms/alg-1/alg-1-s1');
  await expect(page.locator('article')).toContainText('<img');
  await expect(page.locator('article img')).toHaveCount(0);
  await page.getByRole('tab', { name: 'C++' }).click();
  await expect(page.getByRole('tabpanel')).toContainText('cout << 1');
});

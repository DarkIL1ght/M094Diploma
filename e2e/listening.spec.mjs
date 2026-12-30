import { test, expect } from '@playwright/test';

test('аудирование B-08 учитывает два серверных разрешения и останавливается при переходе', async ({ page }) => {
  await page.addInitScript(() => {
    window.audioCalls = [];
    window.audioVoices = [];
    window.SpeechSynthesisUtterance = class {};
    Object.defineProperty(window, 'speechSynthesis', { value: {
      getVoices: () => window.audioVoices,
      speak: () => window.audioCalls.push('speak'),
      cancel: () => window.audioCalls.push('cancel'),
    } });
  });
  await page.goto('/kt/new/research');
  await page.getByRole('button', { name: 'Начать КТ' }).click();
  await expect(page.getByRole('timer')).toBeVisible();
  const id = new URL(page.url()).pathname.split('/').at(-1);
  const url = '/api/kt/attempts/' + id;
  const data = await (await page.request.get(url)).json();
  let audioTask;
  for (const item of data.tasks.filter(item => item.block === 'english')) {
    const task = await (await page.request.get(url + '/tasks/' + item.id)).json();
    if (task.listen) {
      audioTask = { ...item, lang: task.listen.lang };
      break;
    }
  }
  expect(audioTask).toBeDefined();
  const listenUrl = url + '/tasks/' + audioTask.id + '/listen';
  const play = page.getByRole('button', { name: 'Прослушать', exact: true });
  await page.getByRole('button', { name: 'Задание ' + audioTask.position + ', без ответа', exact: true }).click();
  for (const width of [360, 1440]) {
    await page.setViewportSize({ width, height: 850 });
    await expect(play).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
  }
  await page.evaluate(() => { window.audioVoices = [{ lang: 'ru-RU' }]; });
  await play.click();
  await expect(page.getByText(/голос для озвучивания недоступен/)).toBeVisible();
  await expect(page.getByText(/прослушиваний: 2/)).toBeVisible();
  await page.evaluate(() => { window.audioVoices = []; });
  await play.click();
  await expect(page.getByText(/прослушиваний: 1/)).toBeVisible();
  expect(await page.evaluate(() => window.audioCalls)).toEqual(['speak']);
  const other = data.tasks.find(task => task.id !== audioTask.id);
  await page.getByRole('button', { name: 'Задание ' + other.position + ', без ответа', exact: true }).click();
  await expect.poll(() => page.evaluate(() => window.audioCalls)).toEqual(['speak', 'cancel']);
  await page.getByRole('button', { name: 'Задание ' + audioTask.position + ', без ответа', exact: true }).click();
  await expect(page.getByText(/прослушиваний: 1/)).toBeVisible();
  await page.reload();
  await expect(page.getByText(/прослушиваний: 1/)).toBeVisible();
  await page.evaluate(lang => { window.audioVoices = [{ lang, localService: true }]; }, audioTask.lang);
  await play.click();
  await page.getByRole('button', { name: 'Остановить', exact: true }).click();
  await expect(play).toBeDisabled();
  const response = await page.request.post(listenUrl);
  expect(response.status()).toBe(409);
  expect((await response.json()).code).toBe('listen_limit');
});

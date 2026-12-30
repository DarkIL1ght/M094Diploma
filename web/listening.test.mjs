import { test } from 'node:test';
import assert from 'node:assert/strict';
import { listeningPlayer } from './listening.js';

function setup(request, getVoices) {
  const controller = new AbortController();
  const played = [];
  const states = [];
  const endings = [];
  const player = listeningPlayer({
    attemptId: 'a', task: { id: 'b', listen: { lang: 'en-US', text: 'Test', max_plays: 2, plays_left: 2 } },
    signal: controller.signal, api: { request },
    speech: { getVoices, speak: item => played.push(item), cancel: () => played.push('cancel') },
    Utterance: class {}, onChange: state => states.push(state), onAttemptEnded: () => endings.push('ended'),
  });
  return { player, played, states, controller, endings };
}

test('два разрешения сервера, двойной клик и остановка без возврата попытки', async () => {
  let left = 2;
  const { player, played } = setup(async (path, options) => {
    assert.equal(path, '/api/kt/attempts/a/tasks/b/listen');
    assert.equal(options.method, 'POST');
    return { plays_left: --left };
  });
  await Promise.all([player.play(), player.play()]);
  assert.equal(played[0].lang, 'en-US');
  player.stop();
  await player.play();
  played[2].onend();
  await player.play();
  assert.equal(left, 0);
  assert.equal(played.length, 3);
});

test('пустой список голосов при первом клике оставляет выбор браузеру', async () => {
  let voices = [];
  const { player, played } = setup(async () => ({ plays_left: 1 }), () => voices);
  await player.play();
  assert.equal(played[0].lang, 'en-US');
  assert.equal(played[0].voice, undefined);
  played[0].onend();
  voices = [{ lang: 'en-GB' }];
  await player.play();
  assert.equal(played[1].voice, voices[0]);
});

test('загруженный список без подходящего голоса не расходует разрешение', async () => {
  const { player, played, states } = setup(() => assert.fail('POST не ожидается'), () => [{ lang: 'ru-RU' }]);
  await player.play();
  assert.equal(played.length, 0);
  assert.equal(states.at(-1).left, 2);
  assert.match(states.at(-1).message, /голос.+недоступен/);
});

test('только listen_limit обнуляет счётчик при отказе API', async () => {
  const denied = setup(async () => { throw Object.assign(new Error(), { status: 409, code: 'listen_limit' }); });
  await denied.player.play();
  assert.equal(denied.states.at(-1).left, 0);
  assert.equal(denied.played.length, 0);
  for (const error of [{ status: 409, code: 'other' }, { kind: 'network' }]) {
    const temp = setup(async () => { throw Object.assign(new Error(), error); });
    await temp.player.play();
    assert.equal(temp.states.at(-1).left, 2);
    assert.equal(temp.states.at(-1).ended, false);
    assert.equal(temp.played.length, 0);
  }
});

test('истёкшая или завершённая попытка останавливает плеер без потери счётчика', async () => {
  for (const code of ['attempt_expired', 'attempt_finished']) {
    const denied = setup(async () => { throw Object.assign(new Error(), { status: 409, code }); });
    await denied.player.play();
    await denied.player.play();
    assert.deepEqual(denied.endings, ['ended']);
    assert.equal(denied.states.at(-1).left, 2);
    assert.equal(denied.states.at(-1).ended, true);
    assert.equal(denied.played.length, 0);
  }
});

test('отмена при уходе с задания не запускает речь', async () => {
  const pending = setup(async () => ({ plays_left: 1 }));
  const done = pending.player.play();
  pending.controller.abort();
  await done;
  assert.equal(pending.played.length, 0);
});

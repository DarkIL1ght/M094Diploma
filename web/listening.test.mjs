import { test } from 'node:test';
import assert from 'node:assert/strict';
import { listeningPlayer } from './listening.js';

function setup(request) {
  const controller = new AbortController();
  const played = [];
  const states = [];
  const player = listeningPlayer({
    attemptId: 'a', task: { id: 'b', listen: { lang: 'en-US', text: 'Test', max_plays: 2, plays_left: 2 } },
    signal: controller.signal, api: { request },
    speech: { speak: item => played.push(item), cancel: () => played.push('cancel') },
    Utterance: class {}, onChange: state => states.push(state),
  });
  return { player, played, states, controller };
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

test('409 и отмена при уходе с задания не запускают речь', async () => {
  const denied = setup(async () => { throw Object.assign(new Error(), { status: 409 }); });
  await denied.player.play();
  assert.equal(denied.states.at(-1).left, 0);
  assert.equal(denied.played.length, 0);
  const pending = setup(async () => ({ plays_left: 1 }));
  const done = pending.player.play();
  pending.controller.abort();
  await done;
  assert.equal(pending.played.length, 0);
});

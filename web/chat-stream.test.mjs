import { test } from 'node:test';
import assert from 'node:assert/strict';
import { streamMessage } from './chat-stream.js';

function events(source) {
  const body = new ReadableStream({
    start(controller) {
      for (const byte of new TextEncoder().encode(source)) controller.enqueue(Uint8Array.of(byte));
      controller.close();
    },
  });
  return new Response(body, { headers: { 'Content-Type': 'text/event-stream' } });
}

test('собирает UTF-8 и CRLF при разделении на байты и передаёт контекст', async t => {
  const context = { type: 'section', id: 's1' };
  t.mock.method(globalThis, 'fetch', async (path, init) => {
    assert.equal(path, '/api/ai/chats/a%2Fb/messages');
    assert.deepEqual(JSON.parse(init.body), { text: 'Как?', context });
    return events(': ping\r\n\r\nevent: delta\r\ndata: {"text":"Привет"}\r\n\r\nevent: done\ndata: {"finish":"stop"}\n\n');
  });
  const received = [];
  const data = await streamMessage({ chatId: 'a/b', text: 'Как?', context, onEvent: e => received.push(e) });
  assert.equal(received[0].data.text, 'Привет');
  assert.equal(data.finish, 'stop');
});

test('сохраняет частичный ответ при обрыве', async t => {
  t.mock.method(globalThis, 'fetch', async () => events('event: delta\ndata: {"text":"А"}\n\n'));
  const received = [];
  await assert.rejects(streamMessage({ onEvent: e => received.push(e) }), /прерван/);
  assert.equal(received[0].data.text, 'А');
});

test('остановка во время ответа отменяет чтение и не пропускает следующий фрагмент', async t => {
  const stop = new AbortController();
  const chunks = [];
  t.mock.method(globalThis, 'fetch', async () => events(
    'event: delta\ndata: {"text":"один"}\n\nevent: delta\ndata: {"text":"два"}\n\n'));
  await assert.rejects(streamMessage({
    chatId: 'demo', text: 'Вопрос', signal: stop.signal,
    onEvent(event) {
      chunks.push(event.data.text);
      stop.abort();
    },
  }), { name: 'AbortError' });
  assert.deepEqual(chunks, ['один']);
});

test('обрабатывает лимит до потока и ошибку внутри потока', async t => {
  const request = t.mock.method(globalThis, 'fetch', async () => Response.json({ code: 'ai_limit' },
    { status: 429, headers: { 'Retry-After': '10' } }));
  await assert.rejects(streamMessage({ chatId: '1' }), { status: 429, retryAfter: 10 });
  request.mock.mockImplementation(async () => events('event: error\ndata: {"code":"ai_unavailable","message":"Ошибка"}\n\n'));
  await assert.rejects(streamMessage({ explain: { attempt_id: 'a', question_id: 'q' } }), { code: 'ai_unavailable' });
});

import { ApiError, createApi } from './api.js';
import { createButton, createInput } from './components.js';

function parseEvent(block) {
  let type = 'message';
  const data = [];
  for (const line of block.split(/\r?\n/)) {
    if (line.startsWith('event:')) type = line.slice(6).trim();
    if (line.startsWith('data:')) data.push(line.slice(5).trimStart());
  }
  if (!data.length || !['start', 'delta', 'done', 'error'].includes(type)) return null;
  return { type, data: JSON.parse(data.join('\n')) };
}

export async function streamMessage({ chatId, text, context, explain, signal, onEvent }) {
  const endpoint = explain ? '/api/ai/explain' : '/api/ai/chats/' + encodeURIComponent(chatId) + '/messages';
  const response = await fetch(endpoint, {
    method: 'POST', credentials: 'same-origin', signal,
    headers: { Accept: 'text/event-stream', 'Content-Type': 'application/json' },
    body: JSON.stringify(explain ?? { text, context }),
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    const delay = response.headers.get('Retry-After');
    throw new ApiError(error?.message || 'ИИ-наставник недоступен.', {
      kind: 'http', code: error?.code, status: response.status, retryAfter: delay ? Number(delay) : undefined,
    });
  }
  if (!response.body || !response.headers.get('Content-Type')?.startsWith('text/event-stream')) {
    throw new Error('Ожидался поток ответа.');
  }
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  try {
    while (true) {
      const { value, done } = await reader.read();
      buffer += decoder.decode(value, { stream: !done });
      const blocks = buffer.split(/\r?\n\r?\n/);
      buffer = blocks.pop();
      for (const block of blocks) {
        signal?.throwIfAborted();
        const event = parseEvent(block);
        if (!event) continue;
        if (event.type === 'error') {
          throw new ApiError(event.data.message, { kind: 'stream', code: event.data.code });
        }
        onEvent(event);
        if (event.type === 'done') return event.data;
      }
      if (done) throw new Error('Ответ прерван. Полученная часть сохранена на экране.');
    }
  } finally {
    await reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}

export function createChatForm(chatId, context, signal, conversation) {
  const form = document.createElement('form');
  const { field, input } = createInput({ label: 'Вопрос ИИ-наставнику' });
  input.maxLength = 4000;
  input.required = true;
  const send = createButton('Отправить', { type: 'submit' });
  const stop = createButton('Стоп', { variant: 'secondary' });
  const status = document.createElement('p');
  status.setAttribute('role', 'status');
  let active;
  stop.hidden = true;
  stop.onclick = () => active?.abort();
  form.onsubmit = async event => {
    event.preventDefault();
    const text = input.value.trim();
    if (active || !text || signal.aborted) return;
    active = new AbortController();
    stop.hidden = false;
    send.disabled = input.disabled = true;
    const question = document.createElement('p');
    question.textContent = 'Вы · ' + text;
    const answer = document.createElement('p');
    conversation.append(question, answer);
    status.textContent = 'Ожидаем ответ…';
    const requestSignal = globalThis.AbortSignal.any([signal, active.signal]);
    try {
      if (!chatId) {
        const chat = await createApi().request('/api/ai/chats', {
          method: 'POST', json: { context }, signal: requestSignal,
        });
        requestSignal.throwIfAborted();
        chatId = chat.id;
        history.replaceState(null, '', '/ai/' + encodeURIComponent(chatId));
      }
      const result = await streamMessage({
        chatId, text, context, signal: requestSignal,
        onEvent({ type, data }) {
          if (type === 'delta') answer.append(data.text);
        },
      });
      status.textContent = { stop: 'Ответ получен', truncated: 'Ответ ограничен по длине', blocked: 'Ответ остановлен фильтром' }[result.finish];
      if (Number.isInteger(result.remaining)) status.textContent += ' · Осталось запросов: ' + result.remaining;
      send.textContent = 'Отправить';
      input.value = '';
    } catch (error) {
      if (signal.aborted) return;
      if (!answer.textContent) question.remove();
      if (active.signal.aborted) status.textContent = 'Остановлено';
      else if (error.status === 429) status.textContent = 'Лимит исчерпан.' +
        (error.retryAfter > 0 ? ' Повторите через ' + error.retryAfter + ' с.' : '');
      else status.textContent = error.kind === 'stream' ? error.message : 'Ответ недоступен или прерван. Попробуйте ещё раз.';
      send.textContent = 'Повторить';
    } finally {
      stop.hidden = true;
      send.disabled = input.disabled = false;
      active = null;
    }
  };
  form.append(status, field, send, stop);
  return form;
}

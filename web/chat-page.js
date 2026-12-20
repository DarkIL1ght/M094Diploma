import { createApi } from './api.js';
import { createChatForm } from './chat-stream.js';
import { pageLink } from './layout.js';
import { matchRoute } from './router.js';

const api = createApi();

class ChatPanel extends HTMLElement {
  controller = new AbortController();

  disconnectedCallback() {
    this.controller.abort();
  }
}

window.customElements.define('chat-panel', ChatPanel);

function paragraph(text) {
  const row = document.createElement('p');
  row.textContent = text;
  return row;
}

export function chatPage(route) {
  const page = document.createElement('div');
  page.className = 'page';
  const panel = document.createElement('chat-panel');
  panel.className = 'page-content';
  panel.style.display = 'block';
  panel.style.overflowWrap = 'anywhere';
  const { signal } = panel.controller;
  const heading = document.createElement('h1');
  heading.textContent = route.title;
  const nav = document.createElement('p');
  if (route.path !== '/ai/history') nav.append(pageLink('/ai/history', 'История чатов'));
  nav.append(' ', pageLink('/ai', 'Новый чат'));
  const status = paragraph('Загрузка…');
  status.setAttribute('role', 'status');
  panel.append(heading, nav, status);
  page.append(panel);
  const { chatId } = matchRoute(location.pathname).params;

  async function load() {
    await api.getMe({ signal });
    if (route.path === '/ai/history') {
      const data = await api.request('/api/ai/chats', { signal });
      status.textContent = data.items.length ? '' : 'Чатов пока нет.';
      for (const item of data.items) {
        const row = paragraph(item.updated_at.slice(0, 10) + ' · ');
        row.append(pageLink('/ai/' + encodeURIComponent(item.id), item.title || 'Без названия'));
        panel.append(row);
      }
      return;
    }
    const conversation = document.createElement('div');
    conversation.style.whiteSpace = 'pre-wrap';
    let context;
    if (chatId) {
      const chat = await api.request('/api/ai/chats/' + encodeURIComponent(chatId), { signal });
      heading.textContent = chat.title || route.title;
      context = chat.context ?? undefined;
      for (const message of chat.messages) {
        const prefix = message.role === 'user' ? 'Вы' : 'Наставник';
        conversation.append(paragraph(prefix + ' · ' + message.text_md));
        if (message.interrupted) conversation.append(paragraph('Ответ прерван'));
      }
    } else {
      const params = new URLSearchParams(location.search);
      if (params.get('section')) context = { type: 'section', id: params.get('section') };
    }
    if (signal.aborted) return;
    status.textContent = '';
    if (context) {
      const label = context.type === 'question' ? 'Вопрос' : 'Раздел';
      const row = paragraph(label + ' · ' + context.id + ' ');
      row.append(pageLink('/ai', 'Начать без контекста'));
      panel.append(row);
    }
    panel.append(conversation, createChatForm(chatId, context, signal, conversation));
  }

  load().catch(error => {
    if (!signal.aborted) status.textContent = error.status === 404 && chatId
      ? 'Чат не найден или недоступен.' : 'Не удалось загрузить данные наставника.';
  });
  return page;
}

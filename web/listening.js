import { createApi } from './api.js';
import { createButton } from './components.js';

export function listeningPlayer({ attemptId, task, taskId = task.id, signal, onChange, speech = window.speechSynthesis,
  Utterance = window.SpeechSynthesisUtterance, api = createApi() }) {
  const { text, lang, max_plays, plays_left } = task.listen;
  let left = Math.min(plays_left, max_plays, 2);
  let active = null;
  let pending = false;
  const update = (message = '') => onChange({ left, pending, speaking: !!active, message });

  function stop() {
    if (!active) return;
    active.onend = active.onerror = null;
    active = null;
    speech.cancel();
    if (!signal.aborted) update('Остановлено');
  }

  async function play() {
    if (signal.aborted || pending || active || !(left > 0)) return;
    pending = true;
    update('Проверяем доступность…');
    try {
      const baseLanguage = lang.toLowerCase().split('-')[0];
      const voices = speech.getVoices?.();
      const voice = voices?.find(item => item.lang.toLowerCase().split('-')[0] === baseLanguage);
      if (voices && !voice) {
        pending = false;
        update('Подходящий голос для озвучивания недоступен на этом устройстве.');
        return;
      }
      const utterance = new Utterance(text);
      utterance.lang = lang;
      if (voice) utterance.voice = voice;
      const path = '/api/kt/attempts/' + encodeURIComponent(attemptId) + '/tasks/' + encodeURIComponent(taskId) + '/listen';
      const result = await api.request(path, { method: 'POST', signal });
      if (signal.aborted) return;
      if (!Number.isInteger(result.plays_left) || result.plays_left < 0) throw new Error('Некорректный счётчик');
      left = Math.min(left - 1, result.plays_left);
      pending = false;
      active = utterance;
      utterance.onend = () => {
        active = null;
        update();
      };
      utterance.onerror = () => {
        active = null;
        update('Браузер не смог озвучить текст. Попытка учтена.');
      };
      update('Воспроизведение');
      speech.speak(utterance);
    } catch (error) {
      if (signal.aborted) return;
      pending = false;
      const counted = !!active;
      active = null;
      if (error.status === 409) left = 0;
      update(counted ? 'Ошибка озвучивания. Попытка учтена.' :
        error.code === 'listen_limit' ? 'Лимит прослушиваний исчерпан.' : 'Прослушивание недоступно.');
    }
  }
  signal.addEventListener('abort', stop, { once: true });
  update();
  return { play, stop };
}

export function createListening(attemptId, taskId, task, signal) {
  if (!task.listen) return null;
  const box = document.createElement('section');
  if (!window.speechSynthesis || !window.SpeechSynthesisUtterance) {
    box.textContent = 'Этот браузер не поддерживает озвучивание.';
    return box;
  }
  const button = createButton('Прослушать');
  const status = document.createElement('p');
  status.setAttribute('role', 'status');
  const player = listeningPlayer({
    attemptId, taskId, task, signal,
    onChange({ left, pending, speaking, message }) {
      button.disabled = pending || (!speaking && !left);
      button.textContent = speaking ? 'Остановить' : 'Прослушать';
      button.onclick = () => speaking ? player.stop() : player.play();
      status.textContent = (message ? message + ' ' : '') + 'Осталось прослушиваний: ' + left;
    },
  });
  box.append(button, status);
  return box;
}

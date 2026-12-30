import { createApi } from './api.js';
import { createButton } from './components.js';

export function listeningPlayer({ attemptId, task, taskId = task.id, signal, onChange, onAttemptEnded, speech = window.speechSynthesis,
  Utterance = window.SpeechSynthesisUtterance, api = createApi() }) {
  const { text, lang, max_plays, plays_left } = task.listen;
  let left = Math.min(plays_left, max_plays, 2);
  let active = null;
  let pending = false;
  let ended = false;
  const update = (message = '') => onChange({ left, pending, speaking: !!active, ended, message });

  function stop() {
    if (!active) return;
    active.onend = active.onerror = null;
    active = null;
    speech.cancel();
    if (!signal.aborted) update('Остановлено');
  }

  async function play() {
    if (signal.aborted || pending || active || ended || !(left > 0)) return;
    pending = true;
    update('Проверяем доступность…');
    try {
      const baseLanguage = lang.toLowerCase().split('-')[0];
      const voices = speech.getVoices?.();
      const voice = voices?.find(item => item.lang.toLowerCase().split('-')[0] === baseLanguage);
      if (voices?.length && !voice) {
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
      if (counted) {
        update('Ошибка озвучивания. Попытка учтена.');
      } else if (error.code === 'listen_limit') {
        left = 0;
        update('Лимит прослушиваний исчерпан.');
      } else if (error.code === 'attempt_expired' || error.code === 'attempt_finished') {
        ended = true;
        update(error.code === 'attempt_expired' ? 'Время попытки истекло.' : 'Попытка завершена.');
        onAttemptEnded?.();
      } else if (error.kind === 'network') {
        update('Не удалось связаться с сервером. Повторите попытку.');
      } else {
        update('Прослушивание недоступно.');
      }
    }
  }
  signal.addEventListener('abort', stop, { once: true });
  update();
  return { play, stop };
}

export function createListening(attemptId, taskId, task, signal, onAttemptEnded) {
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
    attemptId, taskId, task, signal, onAttemptEnded,
    onChange({ left, pending, speaking, ended, message }) {
      button.disabled = ended || pending || (!speaking && !left);
      button.textContent = speaking ? 'Остановить' : 'Прослушать';
      button.onclick = () => speaking ? player.stop() : player.play();
      status.textContent = (message ? message + ' ' : '') + 'Осталось прослушиваний: ' + left;
    },
  });
  box.append(button, status);
  return box;
}

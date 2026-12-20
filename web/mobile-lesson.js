import { createButton } from './components.js';

export function swipeDirection(dx, dy) {
  if (Math.abs(dx) < 64 || Math.abs(dx) < Math.abs(dy) * 2) return null;
  return dx < 0 ? 'next' : 'previous';
}

export function mobileLesson(page, toc, article, previous, next, signal) {
  const compact = window.matchMedia('(max-width: 1023px)');
  const open = createButton('Оглавление', { variant: 'secondary' });
  open.classList.add('toc-open');
  open.setAttribute('aria-haspopup', 'dialog');
  const close = createButton('Закрыть', { variant: 'secondary' });
  const dialog = document.createElement('dialog');
  dialog.className = 'site-menu';
  dialog.setAttribute('aria-label', 'Оглавление');
  dialog.append(close);
  page.prepend(open, dialog);
  function resize() {
    open.hidden = !compact.matches;
    if (dialog.open) dialog.close();
    if (compact.matches) dialog.append(toc);
    else page.insertBefore(toc, article.parentElement);
    toc.open = true;
  }
  resize();
  compact.addEventListener('change', resize, { signal });
  open.onclick = () => dialog.showModal();
  close.onclick = () => dialog.close();
  signal.addEventListener('abort', () => dialog.close(), { once: true });

  let start;
  article.addEventListener('touchstart', event => {
    start = compact.matches && event.touches.length === 1 &&
      !event.target.closest('pre,.table-scroll,.ui-tabs,button,a') ? event.touches[0] : null;
  }, { passive: true });
  article.addEventListener('touchcancel', () => { start = null; });
  article.addEventListener('touchend', event => {
    if (!start || !window.getSelection()?.isCollapsed) return;
    const end = event.changedTouches[0];
    const direction = swipeDirection(end.clientX - start.clientX, end.clientY - start.clientY);
    start = null;
    if (direction === 'previous') previous?.click();
    if (direction === 'next') next?.click();
  }, { passive: true });
}

import { createLayout } from './layout.js';
import { startRouter } from './router.js';
import { createView } from './views.js';
import { studyView } from './study.js';

const showPage = createLayout(document.querySelector('#app'));

let currentPage;
startRouter(({ route, params }, { focus = true } = {}) => {
  currentPage?.abort();
  currentPage = new AbortController();
  document.title = `${route.title} · ExamPrep`;
  const view = route.path?.startsWith('/learn')
    ? studyView(params, currentPage.signal)
    : createView(route, params);
  showPage(route, view, focus);
});

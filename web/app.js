import { createLayout } from './layout.js';
import { startRouter } from './router.js';
import { createView } from './views.js';
import { studyView } from './study.js';
import { setupSearch } from './search.js';

const showPage = createLayout(document.querySelector('#app'));
const resetSearch = setupSearch(document.querySelector('.header-inner'));

let currentPage;
startRouter(({ route, params }, { focus = true } = {}) => {
  currentPage?.abort();
  resetSearch();
  currentPage = new AbortController();
  document.title = `${route.title} · ExamPrep`;
  const view = route.path?.startsWith('/learn')
    ? studyView(params, currentPage.signal)
    : createView(route, params);
  showPage(route, view, focus);
});

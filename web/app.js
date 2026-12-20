import { profileView } from './profile.js';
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
  if (route.path === '/me' || route.path === '/me/achievements') {
    currentPage = new AbortController();
    document.title = `${route.title} · ExamPrep`;
    return showPage(route, profileView(route, currentPage.signal), focus);
  }
  currentPage = new AbortController();
  document.title = `${route.title} · ExamPrep`;
  const view = route.path?.startsWith('/learn')
    ? studyView(params, currentPage.signal)
    : createView(route, params);
  showPage(route, view, focus);
});

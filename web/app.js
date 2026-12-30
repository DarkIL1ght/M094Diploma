import { profileView } from './profile.js';
import { createLayout } from './layout.js';
import { startRouter } from './router.js';
import { planView } from './plan.js';
import { createView } from './views.js';
import { examView } from './exam.js';
import { studyView } from './study.js';
import { setupSearch } from './search.js';
import { quizView } from './quiz.js';
import { practiceView } from './practice.js';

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
  if (route.section === 'plan') {
    document.title = `${route.title} · ExamPrep`;
    return showPage(route, planView(route, currentPage.signal), focus);
  }
  document.title = `${route.title} · ExamPrep`;
  let view;
  if (route.path?.startsWith('/learn')) view = studyView(params, currentPage.signal);
  else if (route.section === 'kt') view = examView(route, params, currentPage.signal);
  else if (route.path?.startsWith('/test/')) view = quizView(route, params.attemptId, currentPage.signal);
  else if (route.section === 'practice') view = practiceView(route, currentPage.signal);
  else view = createView(route, params);
  showPage(route, view, focus);
});

// Package quiztest — quiz.Store в памяти для тестов сервиса и HTTP-слоя без базы. Правила проверки и «ошибок» —
// те же функции quiz.Correct и quiz.InMistakes, что у хранилища на Postgres.
package quiztest

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// Question — вопрос контента. Correct — ext_id верных вариантов.
type Question struct {
	quiz.Question
	Correct       []string
	ExplanationMD string
	SectionID     string
}

// Topic — тема с вопросами.
type Topic struct {
	ID, Title string
	Questions []Question
}

type attempt struct {
	quiz.Attempt
	sessionID, topicID string
	result             *quiz.Result
	graded             map[string]bool
}

// at — номер последнего ответа на вопрос: чем меньше, тем давнее.
type progress struct{ answered, correct, streak, at int }

// Store — темы и тесты в памяти. Err, если задан, возвращает каждый метод.
type Store struct {
	Topics []Topic
	Err    error

	mu       sync.Mutex
	attempts []*attempt
	progress map[string]map[string]progress // сессия → вопрос → счётчики
	answers  int                            // сколько ответов учтено: источник progress.at
	xp       map[string]int                 // сессия → XP за тесты; заданий дня здесь нет
}

var _ quiz.Store = (*Store)(nil)

// New — хранилище с темами.
func New(topics ...Topic) *Store { return &Store{Topics: topics} }

func (s *Store) topic(id string) (Topic, bool) {
	i := slices.IndexFunc(s.Topics, func(t Topic) bool { return t.ID == id })
	if i < 0 {
		return Topic{}, false
	}
	return s.Topics[i], true
}

func (s *Store) question(id string) (Question, bool) {
	for _, t := range s.Topics {
		if i := slices.IndexFunc(t.Questions, func(q Question) bool { return q.ID == id }); i >= 0 {
			return t.Questions[i], true
		}
	}
	return Question{}, false
}

func (s *Store) TopicTitle(_ context.Context, topicID string) (string, error) {
	if s.Err != nil {
		return "", s.Err
	}
	t, ok := s.topic(topicID)
	if !ok {
		return "", quiz.ErrNotFound
	}
	return t.Title, nil
}

func (s *Store) Candidates(_ context.Context, sessionID, topicID string) ([]quiz.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	t, _ := s.topic(topicID)
	out := make([]quiz.Candidate, len(t.Questions))
	for i, q := range t.Questions {
		out[i] = s.candidate(sessionID, q)
	}
	return out, nil
}

func (s *Store) candidate(sessionID string, q Question) quiz.Candidate {
	p := s.progress[sessionID][q.ID]
	return quiz.Candidate{ID: q.ID, SharedID: q.SharedID, Subject: q.Subject, TopicID: q.TopicID, Kind: q.Kind, Answered: p.answered, Correct: p.correct}
}

func (s *Store) SubjectCandidates(_ context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	var out []quiz.Candidate
	for _, t := range s.Topics {
		for _, q := range t.Questions {
			if slices.Contains(subjects, q.Subject) {
				out = append(out, s.candidate(sessionID, q))
			}
		}
	}
	return out, nil
}

func (s *Store) MistakeCandidates(_ context.Context, sessionID string) ([]quiz.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	var out []quiz.Candidate
	for _, t := range s.Topics {
		for _, q := range t.Questions {
			if p := s.progress[sessionID][q.ID]; quiz.InMistakes(p.answered, p.correct, p.streak) {
				out = append(out, s.candidate(sessionID, q))
			}
		}
	}
	slices.SortStableFunc(out, func(a, b quiz.Candidate) int {
		return s.progress[sessionID][a.ID].at - s.progress[sessionID][b.ID].at
	})
	return out, nil
}

func (s *Store) ActiveID(_ context.Context, sessionID, mode, topicID string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return "", s.Err
	}
	for _, a := range s.attempts {
		if a.sessionID == sessionID && a.Mode == mode && a.topicID == topicID && a.result == nil {
			return a.ID, nil
		}
	}
	return "", nil
}

func (s *Store) Create(ctx context.Context, sessionID string, n quiz.NewAttempt) (string, bool, error) {
	if id, err := s.ActiveID(ctx, sessionID, n.Mode, n.TopicID); err != nil || id != "" {
		return id, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &attempt{sessionID: sessionID, topicID: n.TopicID, Attempt: quiz.Attempt{
		ID: "test-" + strconv.Itoa(len(s.attempts)+1), Mode: n.Mode, Title: n.Title, Status: quiz.Active,
		StartedAt: n.StartedAt.UTC(), Answers: map[string][]string{},
	}}
	for _, id := range n.QuestionIDs {
		q, _ := s.question(id)
		a.Questions = append(a.Questions, q.Question)
	}
	s.attempts = append(s.attempts, a)
	return a.ID, true, nil
}

func (s *Store) find(sessionID, attemptID string) (*attempt, error) {
	if s.Err != nil {
		return nil, s.Err
	}
	for _, a := range s.attempts {
		if a.ID == attemptID && a.sessionID == sessionID {
			return a, nil
		}
	}
	return nil, quiz.ErrNotFound
}

func (s *Store) Attempt(_ context.Context, sessionID, attemptID string) (quiz.Attempt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return quiz.Attempt{}, err
	}
	out := a.Attempt
	out.Answers = map[string][]string{}
	for k, v := range a.Answers {
		out.Answers[k] = slices.Clone(v)
	}
	return out, nil
}

func (s *Store) AnswerTarget(_ context.Context, sessionID, attemptID, questionID string) (quiz.AnswerTarget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return quiz.AnswerTarget{}, err
	}
	if a.result != nil {
		return quiz.AnswerTarget{}, quiz.ErrFinished
	}
	i := slices.IndexFunc(a.Questions, func(q quiz.Question) bool { return q.ID == questionID })
	if i < 0 {
		return quiz.AnswerTarget{}, quiz.ErrNotFound
	}
	q := a.Questions[i]
	t := quiz.AnswerTarget{Kind: q.Kind}
	for _, o := range q.Options {
		t.OptionIDs = append(t.OptionIDs, o.ID)
	}
	return t, nil
}

func (s *Store) SaveAnswer(_ context.Context, sessionID, attemptID, questionID string, selected []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return err
	}
	if a.result != nil {
		return quiz.ErrFinished
	}
	if !slices.ContainsFunc(a.Questions, func(q quiz.Question) bool { return q.ID == questionID }) {
		return quiz.ErrNotFound
	}
	if len(selected) == 0 {
		delete(a.Answers, questionID)
	} else {
		a.Answers[questionID] = slices.Clone(selected)
	}
	return nil
}

func (s *Store) Finish(_ context.Context, sessionID, attemptID string, now time.Time) (quiz.Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return quiz.Result{}, err
	}
	if a.result != nil {
		return *a.result, nil
	}
	if s.progress == nil {
		s.progress = map[string]map[string]progress{}
	}
	if s.progress[sessionID] == nil {
		s.progress[sessionID] = map[string]progress{}
	}
	res := quiz.Result{AttemptID: a.ID, Total: len(a.Questions), StartedAt: a.StartedAt, FinishedAt: now.UTC()}
	a.graded = map[string]bool{}
	answered, firstCorrect := 0, 0
	for _, q := range a.Questions {
		full, _ := s.question(q.ID)
		sel := a.Answers[q.ID]
		ok := quiz.Correct(sel, full.Correct)
		a.graded[q.ID] = ok
		if ok {
			res.Correct++
		}
		if len(sel) == 0 {
			continue
		}
		answered++
		old := s.progress[sessionID][q.ID]
		s.answers++
		p := progress{answered: old.answered + 1, correct: old.correct, streak: 0, at: s.answers}
		if ok {
			p.correct++
			p.streak = old.streak + 1
			if old.correct == 0 {
				firstCorrect++
			}
		}
		s.progress[sessionID][q.ID] = p
		wasIn := old.answered > 0 && quiz.InMistakes(old.answered, old.correct, old.streak)
		if quiz.InMistakes(p.answered, p.correct, p.streak) && !wasIn {
			res.MistakesAdded++
		}
	}
	if s.xp == nil {
		s.xp = map[string]int{}
	}
	res.XPAwarded = rewards.TestFinished(res.StartedAt, res.FinishedAt, answered, res.Correct, firstCorrect, res.Total).XP
	res.XPBefore, res.XPAfter = s.xp[sessionID], s.xp[sessionID]+res.XPAwarded
	s.xp[sessionID] = res.XPAfter
	a.result, a.Status = &res, quiz.Finished
	return res, nil
}

func (s *Store) Review(_ context.Context, sessionID, attemptID string) ([]quiz.ReviewItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return nil, err
	}
	if a.result == nil {
		return nil, quiz.ErrNotFinished
	}
	items := make([]quiz.ReviewItem, len(a.Questions))
	for i, q := range a.Questions {
		full, _ := s.question(q.ID)
		items[i] = quiz.ReviewItem{Number: i + 1, Question: q, Selected: slices.Clone(a.Answers[q.ID]),
			Correct: slices.Clone(full.Correct), IsCorrect: a.graded[q.ID], ExplanationMD: full.ExplanationMD,
			SectionID: full.SectionID}
	}
	return items, nil
}

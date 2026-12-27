// Package kttest — kt.Store в памяти для тестов сервиса и HTTP-слоя без базы.
package kttest

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

type task struct {
	question quiztest.Question
	selected []string
	flagged  bool
	plays    int
	points   int
}

type attempt struct {
	kt.Attempt
	sessionID string
	tasks     []*task
	xp        int
}

// Store — вопросы и попытки в памяти. Err, если задан, возвращает каждый метод.
type Store struct {
	Questions []quiztest.Question // внутри предмета — по порядку тем
	Err       error

	mu       sync.Mutex
	attempts []*attempt
	answered map[string]map[string]int // сессия → вопрос → сколько раз отвечали
}

var _ kt.Store = (*Store)(nil)

// New — хранилище с вопросами.
func New(questions ...quiztest.Question) *Store { return &Store{Questions: questions} }

// Rewind сдвигает незавершённые попытки в прошлое, как будто прошло d.
func (s *Store) Rewind(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.attempts {
		if a.Status == kt.Active {
			a.StartedAt, a.DeadlineAt = a.StartedAt.Add(-d), a.DeadlineAt.Add(-d)
		}
	}
}

// Answered — сколько раз сессия отвечала на вопрос.
func (s *Store) Answered(sessionID, questionID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.answered[sessionID][questionID]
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
	return nil, kt.ErrNotFound
}

func (s *Store) findTask(sessionID, attemptID, taskID string) (*attempt, int, error) {
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return nil, 0, err
	}
	i := slices.IndexFunc(a.tasks, func(t *task) bool { return t.question.ID == taskID })
	if i < 0 {
		return nil, 0, kt.ErrNotFound
	}
	return a, i, nil
}

func (a *attempt) state(i int) kt.TaskState {
	t := a.tasks[i]
	return kt.TaskState{ID: t.question.ID, Block: t.question.Subject, Position: i + 1, Answered: len(t.selected) > 0, Flagged: t.flagged}
}

func (a *attempt) open(now time.Time) error {
	switch {
	case a.Status == kt.Finished:
		return kt.ErrFinished
	case a.Status == kt.Expired, !now.Before(a.DeadlineAt):
		return kt.ErrExpired
	}
	return nil
}

func (s *Store) Candidates(_ context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	var out []quiz.Candidate
	for _, q := range s.Questions {
		if slices.Contains(subjects, q.Subject) {
			out = append(out, quiz.Candidate{ID: q.ID, SharedID: q.SharedID, Subject: q.Subject, TopicID: q.TopicID, Kind: q.Kind,
				Answered: s.answered[sessionID][q.ID]})
		}
	}
	return out, nil
}

func (s *Store) Active(_ context.Context, sessionID string) (string, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return "", time.Time{}, s.Err
	}
	for _, a := range s.attempts {
		if a.sessionID == sessionID && a.Status == kt.Active {
			return a.ID, a.DeadlineAt, nil
		}
	}
	return "", time.Time{}, nil
}

func (s *Store) Create(ctx context.Context, sessionID string, n kt.NewAttempt) (string, bool, error) {
	if id, _, err := s.Active(ctx, sessionID); err != nil || id != "" {
		return id, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := &attempt{sessionID: sessionID, Attempt: kt.Attempt{ID: "kt-" + strconv.Itoa(len(s.attempts)+1), Track: n.Track,
		Status: kt.Active, StartedAt: n.StartedAt, DeadlineAt: n.DeadlineAt, MaxPoints: n.MaxPoints}}
	for _, id := range n.QuestionIDs {
		i := slices.IndexFunc(s.Questions, func(q quiztest.Question) bool { return q.ID == id })
		a.tasks = append(a.tasks, &task{question: s.Questions[i]})
	}
	s.attempts = append(s.attempts, a)
	return a.ID, true, nil
}

func (s *Store) Attempt(_ context.Context, sessionID, attemptID string) (kt.Attempt, []kt.TaskState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return kt.Attempt{}, nil, err
	}
	states := make([]kt.TaskState, len(a.tasks))
	for i := range a.tasks {
		states[i] = a.state(i)
	}
	return a.Attempt, states, nil
}

func (s *Store) List(_ context.Context, sessionID string) ([]kt.ListItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return nil, s.Err
	}
	var out []kt.ListItem
	for _, a := range slices.Backward(s.attempts) {
		if a.sessionID != sessionID {
			continue
		}
		it := kt.ListItem{Attempt: a.Attempt, Tasks: len(a.tasks)}
		for i := range a.tasks {
			if a.state(i).Answered {
				it.Answered++
			}
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Store) Task(_ context.Context, sessionID, attemptID, taskID string) (kt.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, i, err := s.findTask(sessionID, attemptID, taskID)
	if err != nil {
		return kt.Task{}, err
	}
	t := a.tasks[i]
	return kt.Task{TaskState: a.state(i), Question: t.question.Question, Selected: slices.Clone(t.selected), Plays: t.plays}, nil
}

func (s *Store) SaveAnswer(_ context.Context, sessionID, attemptID, taskID string, ans kt.Answer, now time.Time) (kt.TaskState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, i, err := s.findTask(sessionID, attemptID, taskID)
	if err != nil {
		return kt.TaskState{}, err
	}
	if err := a.open(now); err != nil {
		return kt.TaskState{}, err
	}
	if ans.Selected != nil {
		a.tasks[i].selected = slices.Clone(*ans.Selected)
	}
	if ans.Flagged != nil {
		a.tasks[i].flagged = *ans.Flagged
	}
	return a.state(i), nil
}

func (s *Store) Play(_ context.Context, sessionID, attemptID, taskID string, maxPlays int, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, i, err := s.findTask(sessionID, attemptID, taskID)
	if err != nil {
		return 0, err
	}
	if err := a.open(now); err != nil {
		return 0, err
	}
	t := a.tasks[i]
	if t.question.ListenText == "" {
		return 0, kt.ErrNotFound
	}
	if t.plays >= maxPlays {
		return 0, kt.ErrListenLimit
	}
	t.plays++
	return t.plays, nil
}

func (s *Store) Close(_ context.Context, sessionID, attemptID string, now time.Time, manual bool, grade kt.Grade) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil || a.Status != kt.Active {
		return err
	}
	switch {
	case !now.Before(a.DeadlineAt):
		a.Status, a.FinishedAt = kt.Expired, a.DeadlineAt
	case manual:
		a.Status, a.FinishedAt = kt.Finished, now
	default:
		return nil
	}
	in := make([]kt.Answered, len(a.tasks))
	for i, t := range a.tasks {
		in[i] = kt.Answered{Block: t.question.Subject, Selected: t.selected, Correct: t.question.Correct}
	}
	out := grade(a.Track, in)
	a.Total, a.Passed = out.Total, out.Passed
	if s.answered == nil {
		s.answered = map[string]map[string]int{}
	}
	if s.answered[sessionID] == nil {
		s.answered[sessionID] = map[string]int{}
	}
	answered, full := 0, 0
	for i, t := range a.tasks {
		t.points = out.Points[i]
		if len(t.selected) > 0 {
			answered++
			s.answered[sessionID][t.question.ID]++
		}
		if out.Full[i] {
			full++
		}
	}
	a.xp = rewards.KTFinished(a.StartedAt, a.FinishedAt, answered, full, out.Total, out.Passed).XP
	return nil
}

func (s *Store) Scores(_ context.Context, sessionID, attemptID string) (kt.Scores, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return kt.Scores{}, err
	}
	if a.Status == kt.Active {
		return kt.Scores{}, kt.ErrNotFinished
	}
	out := kt.Scores{Attempt: a.Attempt, ByBlock: map[string]int{}, Tasks: map[string]int{}, XPAwarded: a.xp}
	for _, t := range a.tasks {
		out.ByBlock[t.question.Subject] += t.points
		out.Tasks[t.question.Subject]++
	}
	for _, p := range s.attempts {
		if p == a {
			break
		}
		if p.sessionID == sessionID && p.Track == a.Track && p.Status != kt.Active {
			out.Previous = &p.Total
		}
	}
	return out, nil
}

func (s *Store) Review(_ context.Context, sessionID, attemptID string) ([]kt.ReviewItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.find(sessionID, attemptID)
	if err != nil {
		return nil, err
	}
	if a.Status == kt.Active {
		return nil, kt.ErrNotFinished
	}
	number := map[string]int{}
	var out []kt.ReviewItem
	for _, t := range a.tasks {
		b := t.question.Subject
		number[b]++
		out = append(out, kt.ReviewItem{Block: b, Number: number[b], Question: t.question.Question, Selected: slices.Clone(t.selected),
			Correct: t.question.Correct, Points: t.points, ExplanationMD: t.question.ExplanationMD, SectionID: t.question.SectionID})
	}
	return out, nil
}

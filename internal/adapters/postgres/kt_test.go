package postgres_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	examfile "github.com/DarkIL1ght/M094Diploma/content"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
)

// kt — сервис КТ на контенте quizSeed: в блоке «Базы данных» q1–q4 (q4 — «несколько ответов»), в английском — q-en
// (аудирование); ТГО и алгоритмов нет, поэтому вариант неполный.
func (e quizEnv) kt(t *testing.T) *kt.Service {
	t.Helper()
	cfg, err := kt.ParseConfig(examfile.ExamConfig)
	if err != nil {
		t.Fatal(err)
	}
	return kt.New(postgres.NewKTStore(e.pool), cfg)
}

func ktStart(t *testing.T, svc *kt.Service, track string) kt.State {
	t.Helper()
	a, err := svc.Start(context.Background(), "me", track)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func ktAnswer(t *testing.T, svc *kt.Service, a kt.State, q string, selected ...string) kt.TaskState {
	t.Helper()
	s, _, err := svc.Answer(context.Background(), "me", a.ID, q, kt.Answer{Selected: &selected})
	if err != nil {
		t.Fatalf("ответ на %s: %v", q, err)
	}
	return s
}

// rewind сдвигает идущие попытки в прошлое, как будто прошло d.
func (e quizEnv) rewind(t *testing.T, d time.Duration) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), `
		update kt_attempts set started_at = started_at - $1::interval, deadline_at = deadline_at - $1::interval
		where status = 'active'`, d); err != nil {
		t.Fatal(err)
	}
}

func TestKTFromStartToReview(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	a := ktStart(t, svc, "research")
	if a.Status != kt.Active || a.MaxPoints != 9 || !a.Partial || a.DeadlineAt.Sub(a.StartedAt) != 235*time.Minute || len(a.Tasks) != 5 {
		t.Fatalf("попытка: %+v", a)
	}
	if first := a.Tasks[0]; first != (kt.TaskState{ID: "q-en", Block: "english", Position: 1}) || a.Tasks[4].Block != "databases" {
		t.Fatalf("сетка: %+v", a.Tasks)
	}

	ktAnswer(t, svc, a, "q-en", "a") // верно: 1
	ktAnswer(t, svc, a, "q1", "a")   // верно: 2
	ktAnswer(t, svc, a, "q4", "a")   // пропущен один верный: 1
	ktAnswer(t, svc, a, "q2", "b")   // неверно: 0
	ktAnswer(t, svc, a, "q3", "a")   // ответ снят
	if s := ktAnswer(t, svc, a, "q3"); s.Answered {
		t.Fatalf("ответ не снят: %+v", s)
	}
	yes := true
	if s, left, err := svc.Answer(ctx, "me", a.ID, "q1", kt.Answer{Flagged: &yes}); err != nil || !s.Answered || !s.Flagged || s.Block != "databases" || left <= 0 {
		t.Fatalf("отметка не меняет ответ: %+v, %d, %v", s, left, err)
	}
	task, err := svc.Task(ctx, "me", a.ID, "q1")
	if err != nil || !slices.Equal(task.Selected, []string{"a"}) || !task.Flagged || task.Question.SharedID != "m-orders" || len(task.Question.Options) != 2 || task.Block != "databases" {
		t.Fatalf("задание: %+v, %v", task, err)
	}
	if _, err := svc.Result(ctx, "me", a.ID); !errors.Is(err, kt.ErrNotFinished) {
		t.Fatalf("итог до завершения: %v", err)
	}
	if _, err := svc.Review(ctx, "me", a.ID, "", false); !errors.Is(err, kt.ErrNotFinished) {
		t.Fatalf("разбор до завершения: %v", err)
	}

	r, err := svc.Finish(ctx, "me", a.ID)
	if err != nil || r.Total != 4 || r.ByBlock["databases"] != 3 || r.ByBlock["english"] != 1 || r.MaxPoints != 9 || !r.Partial || r.Tasks["databases"] != 4 || r.Passed || r.Previous != nil || r.Status != kt.Finished {
		t.Fatalf("итог: %+v, %v", r, err)
	}
	again, err := svc.Finish(ctx, "me", a.ID)
	if err != nil || again.Total != 4 || !again.FinishedAt.Equal(r.FinishedAt) {
		t.Fatalf("повторное завершение: %+v, %v", again, err)
	}
	// ответы КТ идут в те же счётчики, что и тесты; неполный балл — ошибка
	for q, want := range map[string][3]int{"q-en": {1, 1, 1}, "q1": {1, 1, 1}, "q4": {1, 0, 0}, "q2": {1, 0, 0}, "q3": {-1, -1, -1}} {
		if got := e.progress(t, q); got != want {
			t.Errorf("счётчики %s: %v, ожидалось %v", q, got, want)
		}
	}
	if l, err := e.practice().Mistakes(ctx, "me"); err != nil || l.Total != 2 {
		t.Errorf("ошибки после КТ: %+v, %v", l, err)
	}

	if _, _, err := svc.Answer(ctx, "me", a.ID, "q1", kt.Answer{Selected: &[]string{"b"}}); !errors.Is(err, kt.ErrFinished) {
		t.Fatalf("ответ после завершения: %v", err)
	}
	items, err := svc.Review(ctx, "me", a.ID, "databases", false)
	if err != nil || len(items) != 4 {
		t.Fatalf("разбор: %d, %v", len(items), err)
	}
	for i, it := range items {
		if it.Number != i+1 || len(it.Question.Options) < 2 || it.ExplanationMD == "" {
			t.Fatalf("задание %d: %+v", i, it)
		}
		if it.Question.ID == "q4" && (it.Points != 1 || it.IsCorrect || !slices.Equal(it.Correct, []string{"a", "b"})) {
			t.Fatalf("q4: %+v", it)
		}
	}
	if wrong, _ := svc.Review(ctx, "me", a.ID, "", true); len(wrong) != 3 {
		t.Fatalf("только ошибки: %d", len(wrong))
	}
}

func TestKTExpiresOnServer(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	a := ktStart(t, svc, "profile")
	ktAnswer(t, svc, a, "q1", "a")
	e.rewind(t, 100*time.Minute)
	if _, _, err := svc.Answer(ctx, "me", a.ID, "q2", kt.Answer{Selected: &[]string{"a"}}); !errors.Is(err, kt.ErrExpired) {
		t.Fatalf("ответ после срока: %v", err)
	}
	r, err := svc.Result(ctx, "me", a.ID)
	if err != nil || r.Status != kt.Expired || r.Total != 2 || !r.FinishedAt.Equal(r.DeadlineAt) || r.Seconds() != 6000 {
		t.Fatalf("итог: %+v, %v", r, err)
	}
	if got := e.progress(t, "q1"); got != [3]int{1, 1, 1} {
		t.Fatalf("счётчики: %v", got)
	}
	// срок проверяет и само хранилище: запрос мог начаться до конца времени, а дойти до базы после
	b := ktStart(t, svc, "profile")
	if _, err := postgres.NewKTStore(e.pool).SaveAnswer(ctx, "me", b.ID, "q1", kt.Answer{Selected: &[]string{"a"}}, b.DeadlineAt); !errors.Is(err, kt.ErrExpired) {
		t.Fatalf("ответ ровно в срок: %v", err)
	}
}

func TestKTHistoryAndPrevious(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	finish := func(track string, right ...string) kt.Result {
		t.Helper()
		a := ktStart(t, svc, track)
		for _, q := range right {
			ktAnswer(t, svc, a, q, "a")
		}
		r, err := svc.Finish(ctx, "me", a.ID)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	finish("profile", "q1")
	finish("research", "q-en")
	last := finish("profile", "q1", "q2")
	if last.Previous == nil || *last.Previous != 2 || last.Total != 4 {
		t.Fatalf("предыдущая попытка того же направления: %+v", last)
	}
	active := ktStart(t, svc, "research")
	items, _, err := svc.List(ctx, "me")
	if err != nil || len(items) != 4 || items[0].ID != active.ID || items[0].Tasks != 5 || items[0].Answered != 0 {
		t.Fatalf("история: %+v, %v", items, err)
	}
	if it := items[1]; it.ID != last.ID || it.Total != 4 || it.Answered != 2 || it.Tasks != 4 || it.MaxPoints != 8 || !it.Partial || it.Status != kt.Finished {
		t.Fatalf("завершённая: %+v", it)
	}
	if l, _, err := svc.List(ctx, "other"); err != nil || len(l) != 0 {
		t.Fatalf("чужая история: %+v, %v", l, err)
	}
}

// Одновременные запросы из двух вкладок: одна попытка, не больше двух прослушиваний, итог считается один раз.
func TestKTConcurrentRequests(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	const n = 8
	var wg sync.WaitGroup
	var mu sync.Mutex
	started, plays := 0, 0
	for range n {
		wg.Go(func() {
			_, err := svc.Start(ctx, "me", "research")
			var active *kt.ActiveError
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				started++
			} else if !errors.As(err, &active) || active.AttemptID == "" {
				t.Errorf("начало: %v", err)
			}
		})
	}
	wg.Wait()
	items, _, err := svc.List(ctx, "me")
	if err != nil || started != 1 || len(items) != 1 {
		t.Fatalf("начато %d, попыток %d, %v", started, len(items), err)
	}
	id := items[0].ID
	for range n {
		wg.Go(func() {
			_, err := svc.Listen(ctx, "me", id, "q-en")
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				plays++
			} else if !errors.Is(err, kt.ErrListenLimit) {
				t.Errorf("прослушивание: %v", err)
			}
		})
	}
	wg.Wait()
	if plays != 2 {
		t.Fatalf("прослушиваний: %d", plays)
	}
	if _, _, err := svc.Answer(ctx, "me", id, "q1", kt.Answer{Selected: &[]string{"b"}}); err != nil {
		t.Fatal(err)
	}
	for range n {
		wg.Go(func() {
			if _, err := svc.Finish(ctx, "me", id); err != nil {
				t.Errorf("завершение: %v", err)
			}
		})
		wg.Go(func() {
			_, _, err := svc.Answer(ctx, "me", id, "q2", kt.Answer{Selected: &[]string{"a"}})
			if err != nil && !errors.Is(err, kt.ErrFinished) {
				t.Errorf("ответ во время завершения: %v", err)
			}
		})
	}
	wg.Wait()
	if got := e.progress(t, "q1"); got != [3]int{1, 0, 0} {
		t.Fatalf("счётчики посчитаны не один раз: %v", got)
	}
}

func TestKTRejects(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	a := ktStart(t, svc, "research")
	yes := true
	for _, c := range []struct{ name, session, attempt, task string }{
		{"чужая", "other", a.ID, "q1"},
		{"не uuid", "me", "kt-0f3a", "q1"},
		{"нет попытки", "me", "0190b3a4-0000-7000-8000-000000000000", "q1"},
		{"нет задания", "me", a.ID, "q9"},
	} {
		errs := map[string]error{}
		_, errs["Task"] = svc.Task(ctx, c.session, c.attempt, c.task)
		_, _, errs["Answer"] = svc.Answer(ctx, c.session, c.attempt, c.task, kt.Answer{Flagged: &yes})
		_, errs["Listen"] = svc.Listen(ctx, c.session, c.attempt, c.task)
		if c.task != "q9" {
			_, errs["Get"] = svc.Get(ctx, c.session, c.attempt)
			_, errs["Finish"] = svc.Finish(ctx, c.session, c.attempt)
			_, errs["Result"] = svc.Result(ctx, c.session, c.attempt)
			_, errs["Review"] = svc.Review(ctx, c.session, c.attempt, "", false)
		}
		for name, err := range errs {
			if !errors.Is(err, kt.ErrNotFound) {
				t.Errorf("%s, %s: %v", c.name, name, err)
			}
		}
	}
	if _, err := svc.Listen(ctx, "me", a.ID, "q1"); !errors.Is(err, kt.ErrNotFound) {
		t.Errorf("прослушивание не у аудирования: %v", err)
	}
	var bad *quiz.InvalidError
	if _, _, err := svc.Answer(ctx, "me", a.ID, "q1", kt.Answer{Selected: &[]string{"a", "b"}}); !errors.As(err, &bad) {
		t.Errorf("два ответа в single: %v", err)
	}
}

// Вопрос, выведенный из оборота между подбором и сохранением, в вариант не попадает, номера остаются подряд.
func TestKTCreateSkipsRetiredQuestion(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewKTStore(e.pool)
	retire := func(ids ...string) {
		t.Helper()
		if _, err := e.pool.Exec(ctx, `update questions set retired_at = now() where ext_id = any($1)`, ids); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	attempt := kt.NewAttempt{Track: "profile", QuestionIDs: []string{"q1", "q2", "q3"}, StartedAt: now, DeadlineAt: now.Add(time.Hour),
		MaxPoints: 6, BlockPoints: map[string]int{"algorithms": 1, "databases": 2}}
	retire("q2")
	id, created, err := st.Create(ctx, "me", attempt)
	if err != nil || !created {
		t.Fatalf("создание: %v, created=%v", err, created)
	}
	a, tasks, err := st.Attempt(ctx, "me", id)
	if err != nil || a.MaxPoints != 4 || len(tasks) != 2 || tasks[0].ID != "q1" || tasks[1].ID != "q3" || tasks[1].Position != 2 {
		t.Fatalf("вариант: %+v, максимум %d, %v", tasks, a.MaxPoints, err)
	}
	retire("q1", "q3")
	if _, _, err := st.Create(ctx, "other", attempt); !errors.Is(err, kt.ErrNoQuestions) {
		t.Fatalf("все вопросы выведены: %v", err)
	}
	if id, _, err := st.Active(ctx, "other"); err != nil || id != "" {
		t.Fatalf("пустая попытка осталась: %q, %v", id, err)
	}
}

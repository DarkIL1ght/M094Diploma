package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres/pgtest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
)

// quizSeed: тема t-db — 4 вопроса (два с общей таблицей, один с кодом и уроком, один «несколько ответов»),
// тема t-listen — один вопрос на аудирование, тема t-empty — без вопросов.
func quizSeed(q4Text string) fstest.MapFS {
	return fstest.MapFS{
		"databases/topics.json": {Data: []byte(`[
			{"ext_id":"t-db","title":"SQL","position":1},
			{"ext_id":"t-empty","title":"Пусто","position":2}]`)},
		"databases/sections.json": {Data: []byte(`[
			{"ext_id":"s-count","topic":"t-db","title":"COUNT","position":1,"body_md":"Агрегаты."}]`)},
		"databases/materials.json": {Data: []byte(`[{"ext_id":"m-orders","body_md":"| id | amount |"}]`)},
		"databases/questions.json": {Data: []byte(`[
			{"ext_id":"q1","topic":"t-db","kind":"single","text_md":"Сколько строк?","shared_material":"m-orders",
			 "explanation_md":"Три.","options":[{"ext_id":"a","text_md":"3","is_correct":true},{"ext_id":"b","text_md":"4","is_correct":false}]},
			{"ext_id":"q2","topic":"t-db","kind":"single","text_md":"Сумма?","shared_material":"m-orders",
			 "explanation_md":"Десять.","options":[{"ext_id":"a","text_md":"10","is_correct":true},{"ext_id":"b","text_md":"11","is_correct":false}]},
			{"ext_id":"q3","topic":"t-db","kind":"single","text_md":"Что вернёт?","code_lang":"sql","code_source":"select count(*) from t;",
			 "explanation_md":"Число строк.","section":"s-count",
			 "options":[{"ext_id":"a","text_md":"число","is_correct":true},{"ext_id":"b","text_md":"строку","is_correct":false}]},
			{"ext_id":"q4","topic":"t-db","kind":"multiple","text_md":"` + q4Text + `",
			 "explanation_md":"COUNT и SUM.","options":[{"ext_id":"a","text_md":"COUNT","is_correct":true},
			 {"ext_id":"b","text_md":"SUM","is_correct":true},{"ext_id":"c","text_md":"WHERE","is_correct":false}]}]`)},
		"english/topics.json": {Data: []byte(`[{"ext_id":"t-listen","title":"Аудирование","position":1}]`)},
		"english/questions.json": {Data: []byte(`[
			{"ext_id":"q-en","topic":"t-listen","kind":"single","text_md":"Why?","listen_text":"Because of snow.","listen_lang":"en-GB",
			 "explanation_md":".","options":[{"ext_id":"a","text_md":"Snow","is_correct":true},{"ext_id":"b","text_md":"Rain","is_correct":false}]}]`)},
	}
}

type quizEnv struct {
	pool *pgxpool.Pool
	svc  *quiz.Service
	seed func(fstest.MapFS)
}

func newQuizEnv(t *testing.T) quizEnv {
	t.Helper()
	pool := pgtest.NewPool(t)
	cs := postgres.NewContentStore(pool)
	env := quizEnv{pool: pool, svc: quiz.New(postgres.NewQuizStore(pool)), seed: func(fs fstest.MapFS) { load(t, cs, fs) }}
	env.seed(quizSeed("Агрегаты?"))
	ss := postgres.NewSessionStore(pool)
	for _, id := range []string{"me", "other"} {
		if err := ss.CreateSession(context.Background(), session.Session{ID: id, DisplayName: "Ник", CreatedAt: time.Now()}, session.HashToken(id)); err != nil {
			t.Fatal(err)
		}
	}
	return env
}

func (e quizEnv) start(t *testing.T, topic string) quiz.Attempt {
	t.Helper()
	a, created, err := e.svc.Create(context.Background(), "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: topic})
	if err != nil || !created {
		t.Fatalf("создание теста: %v, created=%v", err, created)
	}
	return a
}

func (e quizEnv) answer(t *testing.T, a quiz.Attempt, q string, selected ...string) {
	t.Helper()
	if err := e.svc.Answer(context.Background(), "me", a.ID, q, selected); err != nil {
		t.Fatalf("ответ на %s: %v", q, err)
	}
}

// progress — счётчики ответов пользователя на вопрос: answered, correct, correct_streak; нет строки — -1.
func (e quizEnv) progress(t *testing.T, q string) [3]int {
	t.Helper()
	var p [3]int
	err := e.pool.QueryRow(context.Background(), `
		select answered, correct, correct_streak from question_progress
		where session_id = 'me' and question_id = (select id from questions where ext_id = $1)`, q).Scan(&p[0], &p[1], &p[2])
	if err != nil {
		return [3]int{-1, -1, -1}
	}
	return p
}

func ids(qs []quiz.Question) []string {
	out := make([]string, len(qs))
	for i, q := range qs {
		out[i] = q.ID
	}
	return out
}

func TestQuizTopicTestFromStartToReview(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	a := e.start(t, "t-db")

	if a.Mode != "topic" || a.Status != "active" || a.Title != "Тест по теме «SQL»" || len(a.Questions) != 4 {
		t.Fatalf("тест: %+v", a)
	}
	got := ids(a.Questions)
	slices.Sort(got)
	if !slices.Equal(got, []string{"q1", "q2", "q3", "q4"}) {
		t.Fatalf("вопросы: %v", got)
	}
	// вопросы с общей таблицей — подряд
	at := map[string]int{}
	for i, q := range a.Questions {
		at[q.ID] = i
	}
	if d := at["q1"] - at["q2"]; d != 1 && d != -1 {
		t.Fatalf("вопросы с общим материалом не подряд: %v", ids(a.Questions))
	}
	q1, q3 := a.Questions[at["q1"]], a.Questions[at["q3"]]
	if q1.SharedID != "m-orders" || q1.SharedBodyMD != "| id | amount |" || q1.Subject != "databases" || q1.TopicID != "t-db" {
		t.Fatalf("q1: %+v", q1)
	}
	if q3.CodeLang != "sql" || q3.CodeSource == "" || len(q3.Options) != 2 || q3.Options[0] != (quiz.Option{ID: "a", TextMD: "число"}) {
		t.Fatalf("q3: %+v", q3)
	}

	e.answer(t, a, "q1", "a")      // верно
	e.answer(t, a, "q2", "a")      // верно, потом передумал — неверно
	e.answer(t, a, "q2", "b")      //
	e.answer(t, a, "q4", "b", "a") // верно, порядок не важен
	e.answer(t, a, "q3", "a")      // ответ снят — без ответа
	e.answer(t, a, "q3")

	// перезагрузка страницы: ответы на месте, порядок вопросов тот же
	again, err := e.svc.Get(ctx, "me", a.ID)
	if err != nil || !slices.Equal(ids(again.Questions), ids(a.Questions)) {
		t.Fatalf("тест после перезагрузки: %v %v", ids(again.Questions), err)
	}
	if len(again.Answers) != 3 || !slices.Equal(again.Answers["q2"], []string{"b"}) || again.Answers["q3"] != nil {
		t.Fatalf("ответы: %v", again.Answers)
	}

	if _, err := e.svc.Review(ctx, "me", a.ID, false); !errors.Is(err, quiz.ErrNotFinished) {
		t.Fatalf("разбор до завершения: %v", err)
	}
	res, err := e.svc.Finish(ctx, "me", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Correct != 2 || res.Total != 4 || res.MistakesAdded != 1 || res.XPAwarded != 10 || res.XPBefore != 0 || res.XPAfter != 10 || res.AttemptID != a.ID {
		t.Fatalf("итог: %+v", res)
	}
	// повторный вызов — тот же итог, счётчики не меняются второй раз
	res2, err := e.svc.Finish(ctx, "me", a.ID)
	if err != nil || !reflect.DeepEqual(res2, res) {
		t.Fatalf("повторное завершение: %+v, %v (было %+v)", res2, err, res)
	}
	for q, want := range map[string][3]int{"q1": {1, 1, 1}, "q2": {1, 0, 0}, "q4": {1, 1, 1}, "q3": {-1, -1, -1}} {
		if got := e.progress(t, q); got != want {
			t.Errorf("счётчики %s: %v, ожидалось %v", q, got, want)
		}
	}

	if err := e.svc.Answer(ctx, "me", a.ID, "q1", []string{"b"}); !errors.Is(err, quiz.ErrFinished) {
		t.Fatalf("ответ после завершения: %v", err)
	}
	items, err := e.svc.Review(ctx, "me", a.ID, false)
	if err != nil || len(items) != 4 {
		t.Fatalf("разбор: %d, %v", len(items), err)
	}
	for i, it := range items {
		if it.Number != i+1 || it.Question.ID != a.Questions[i].ID {
			t.Fatalf("порядок разбора: %d %s", it.Number, it.Question.ID)
		}
		switch it.Question.ID {
		case "q2":
			if it.IsCorrect || !slices.Equal(it.Selected, []string{"b"}) || !slices.Equal(it.Correct, []string{"a"}) || it.ExplanationMD != "Десять." {
				t.Fatalf("q2 в разборе: %+v", it)
			}
		case "q3":
			if it.IsCorrect || len(it.Selected) != 0 || it.SectionID != "s-count" {
				t.Fatalf("q3 в разборе: %+v", it)
			}
		case "q4":
			if !it.IsCorrect || !slices.Equal(it.Correct, []string{"a", "b"}) {
				t.Fatalf("q4 в разборе: %+v", it)
			}
		}
	}
	mistakes, err := e.svc.Review(ctx, "me", a.ID, true)
	if err != nil || len(mistakes) != 2 {
		t.Fatalf("только ошибки: %d, %v", len(mistakes), err)
	}

	// новый тест по теме после завершения — можно
	if _, created, err := e.svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}); err != nil || !created {
		t.Fatalf("второй тест: %v, created=%v", err, created)
	}
}

func TestQuizMistakesCount(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	finish := func(q1 string) quiz.Result {
		t.Helper()
		a := e.start(t, "t-db")
		e.answer(t, a, "q1", q1)
		res, err := e.svc.Finish(ctx, "me", a.ID)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if r := finish("b"); r.MistakesAdded != 1 {
		t.Fatalf("первая ошибка: %+v", r)
	}
	if r := finish("b"); r.MistakesAdded != 0 {
		t.Fatalf("уже в ошибках — не добавляется второй раз: %+v", r)
	}
	finish("a")
	if got := e.progress(t, "q1"); got != [3]int{3, 1, 1} {
		t.Fatalf("после верного: %v", got)
	}
	finish("a") // два верных подряд — вопрос ушёл из «ошибок»
	if r := finish("b"); r.MistakesAdded != 1 || e.progress(t, "q1") != [3]int{5, 2, 0} {
		t.Fatalf("снова ошибка — снова в списке: %+v, %v", r, e.progress(t, "q1"))
	}
}

func TestQuizContinuesActiveTest(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	a := e.start(t, "t-db")
	e.answer(t, a, "q1", "a")
	b, created, err := e.svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"})
	if err != nil || created || b.ID != a.ID || !slices.Equal(b.Answers["q1"], []string{"a"}) {
		t.Fatalf("незавершённый тест продолжается: %v %v %v", b.ID, created, err)
	}
	// другая тема и другая сессия — свои тесты
	if _, created, err := e.svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-listen"}); err != nil || !created {
		t.Fatalf("другая тема: %v %v", created, err)
	}
	if o, created, err := e.svc.Create(ctx, "other", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}); err != nil || !created || o.ID == a.ID {
		t.Fatalf("другая сессия: %v %v", created, err)
	}
}

// Одновременные «Начать тест» из двух вкладок дают один тест, а не ошибку уникального индекса.
func TestQuizConcurrentCreateGivesOneTest(t *testing.T) {
	e := newQuizEnv(t)
	st := postgres.NewQuizStore(e.pool)
	const n = 8
	ids := make([]string, n)
	created := make([]bool, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			ids[i], created[i], errs[i] = st.Create(context.Background(), "me", quiz.NewAttempt{
				Mode: "topic", TopicID: "t-db", Title: "Т", QuestionIDs: []string{"q1", "q2"}, StartedAt: time.Now()})
		})
	}
	wg.Wait()
	made := 0
	for i := range n {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("вкладка %d: %q, %v (первая %q)", i, ids[i], errs[i], ids[0])
		}
		if created[i] {
			made++
		}
	}
	if made != 1 {
		t.Fatalf("создан %d раз", made)
	}
}

// Одновременные «Завершить» и ответы: XP и счётчики считаются один раз, ответ после проверки не записывается.
func TestQuizConcurrentFinishCountsOnce(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	a := e.start(t, "t-db")
	e.answer(t, a, "q1", "b")
	var wg sync.WaitGroup
	results := make([]quiz.Result, 6)
	errs := make([]error, 6)
	for i := range 6 {
		wg.Go(func() { results[i], errs[i] = e.svc.Finish(ctx, "me", a.ID) })
	}
	for range 6 {
		wg.Go(func() {
			if err := e.svc.Answer(ctx, "me", a.ID, "q2", []string{"a"}); err != nil && !errors.Is(err, quiz.ErrFinished) {
				t.Errorf("ответ во время завершения: %v", err)
			}
		})
	}
	wg.Wait()
	for i := range 6 {
		if errs[i] != nil || !reflect.DeepEqual(results[i], results[0]) {
			t.Fatalf("завершение %d: %+v, %v", i, results[i], errs[i])
		}
	}
	if got := e.progress(t, "q1"); got != [3]int{1, 0, 0} {
		t.Fatalf("счётчики посчитаны не один раз: %v", got)
	}
	// ответ на q2 либо успел до проверки (и вошёл в итог), либо отклонён
	items, _ := e.svc.Review(ctx, "me", a.ID, false)
	for _, it := range items {
		if it.Question.ID == "q2" && it.IsCorrect != (results[0].Correct == 1) {
			t.Fatalf("ответ q2 записан после проверки: %+v, итог %+v", it, results[0])
		}
	}
}

func TestQuizRejects(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	a := e.start(t, "t-db")

	cases := []struct {
		name             string
		session, attempt string
		question         string
		selected         []string
		wantInvalid      bool
		wantErr          error
	}{
		{"чужой тест", "other", a.ID, "q1", []string{"a"}, false, quiz.ErrNotFound},
		{"не uuid", "me", "test-77", "q1", []string{"a"}, false, quiz.ErrNotFound},
		{"нет теста", "me", "0190b3a4-0000-7000-8000-000000000000", "q1", []string{"a"}, false, quiz.ErrNotFound},
		{"вопрос не из теста", "me", a.ID, "q-en", []string{"a"}, false, quiz.ErrNotFound},
		{"чужой вариант", "me", a.ID, "q1", []string{"c"}, true, nil},
		{"два ответа в single", "me", a.ID, "q1", []string{"a", "b"}, true, nil},
		{"повтор варианта", "me", a.ID, "q4", []string{"a", "a"}, true, nil},
	}
	for _, c := range cases {
		err := e.svc.Answer(ctx, c.session, c.attempt, c.question, c.selected)
		var bad *quiz.InvalidError
		if c.wantInvalid != errors.As(err, &bad) || (c.wantErr != nil && !errors.Is(err, c.wantErr)) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	for _, id := range []string{"test-77", "0190b3a4-0000-7000-8000-000000000000"} {
		if _, err := e.svc.Get(ctx, "me", id); !errors.Is(err, quiz.ErrNotFound) {
			t.Errorf("Get %s: %v", id, err)
		}
		if _, err := e.svc.Finish(ctx, "me", id); !errors.Is(err, quiz.ErrNotFound) {
			t.Errorf("Finish %s: %v", id, err)
		}
		if _, err := e.svc.Review(ctx, "me", id, false); !errors.Is(err, quiz.ErrNotFound) {
			t.Errorf("Review %s: %v", id, err)
		}
	}
	if _, err := e.svc.Get(ctx, "other", a.ID); !errors.Is(err, quiz.ErrNotFound) {
		t.Errorf("чужой тест: %v", err)
	}
	for topic, want := range map[string]error{"t-nope": quiz.ErrNotFound, "t-empty": quiz.ErrNoQuestions} {
		if _, _, err := e.svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: topic}); !errors.Is(err, want) {
			t.Errorf("тема %s: %v", topic, err)
		}
	}
}

func TestQuizListeningQuestion(t *testing.T) {
	e := newQuizEnv(t)
	a := e.start(t, "t-listen")
	q := a.Questions[0]
	if q.ListenText != "Because of snow." || q.ListenLang != "en-GB" || q.Subject != "english" {
		t.Fatalf("аудирование: %+v", q)
	}
}

// Выведенный из оборота вопрос в новые тесты не попадает, а в начатом остаётся и проверяется.
func TestQuizRetiredQuestion(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	a := e.start(t, "t-db")
	e.answer(t, a, "q4", "a", "b")

	// q2, q3, q4 пропали из seed — загрузчик помечает их retired_at
	fs := quizSeed("Агрегаты?")
	fs["databases/questions.json"].Data = []byte(`[
		{"ext_id":"q1","topic":"t-db","kind":"single","text_md":"Сколько строк?","shared_material":"m-orders",
		 "explanation_md":"Три.","options":[{"ext_id":"a","text_md":"3","is_correct":true},{"ext_id":"b","text_md":"4","is_correct":false}]}]`)
	e.seed(fs)

	res, err := e.svc.Finish(ctx, "me", a.ID)
	if err != nil || res.Total != 4 || res.Correct != 1 {
		t.Fatalf("начатый тест с выведенным вопросом: %+v, %v", res, err)
	}
	b := e.start(t, "t-db")
	if got := ids(b.Questions); !slices.Equal(got, []string{"q1"}) {
		t.Fatalf("в новом тесте только действующие: %v", got)
	}
}

// Вопрос, выведенный из оборота между подбором и сохранением теста, в тест не попадает; если выбыли все — теста нет.
func TestQuizCreateSkipsRetiredQuestion(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	store := postgres.NewQuizStore(e.pool)
	retire := func(exts ...string) {
		t.Helper()
		if _, err := e.pool.Exec(ctx, `update questions set retired_at = now() where ext_id = any($1)`, exts); err != nil {
			t.Fatal(err)
		}
	}

	retire("q2")
	id, created, err := store.Create(ctx, "me", quiz.NewAttempt{
		Mode: quiz.ModeTopic, TopicID: "t-db", Title: "Тест", QuestionIDs: []string{"q1", "q2", "q3"}, StartedAt: time.Now(),
	})
	if err != nil || !created {
		t.Fatalf("создание: %v, created=%v", err, created)
	}
	a, err := store.Attempt(ctx, "me", id)
	if err != nil || !slices.Equal(ids(a.Questions), []string{"q1", "q3"}) {
		t.Fatalf("в тесте только действующие: %v, %v", ids(a.Questions), err)
	}

	// все вопросы выбыли: пустой тест не сохраняется и не мешает начать следующий
	retire("q1", "q3")
	if _, err := e.svc.Finish(ctx, "me", id); err != nil {
		t.Fatal(err)
	}
	_, created, err = store.Create(ctx, "me", quiz.NewAttempt{
		Mode: quiz.ModeTopic, TopicID: "t-db", Title: "Тест", QuestionIDs: []string{"q1", "q2", "q3"}, StartedAt: time.Now(),
	})
	if !errors.Is(err, quiz.ErrNoQuestions) || created {
		t.Fatalf("все вопросы выбыли: %v, created=%v", err, created)
	}
	if active, err := store.ActiveID(ctx, "me", quiz.ModeTopic, "t-db"); err != nil || active != "" {
		t.Fatalf("пустой тест не должен остаться: %q, %v", active, err)
	}
}

// AnswerTarget: чужой и несуществующий тест — ErrNotFound; завершённый — ErrFinished раньше проверки вопроса.
func TestQuizAnswerTarget(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	store := postgres.NewQuizStore(e.pool)
	a := e.start(t, "t-db")

	tg, err := store.AnswerTarget(ctx, "me", a.ID, "q4")
	if err != nil || tg.Kind != "multiple" || !slices.Equal(tg.OptionIDs, []string{"a", "b", "c"}) {
		t.Fatalf("q4: %+v, %v", tg, err)
	}
	for name, c := range map[string][3]string{
		"чужой тест":         {"other", a.ID, "q1"},
		"не uuid":            {"me", "test-1", "q1"},
		"вопрос не из теста": {"me", a.ID, "q-en"},
		"нет такого вопроса": {"me", a.ID, "q-nope"},
	} {
		if _, err := store.AnswerTarget(ctx, c[0], c[1], c[2]); !errors.Is(err, quiz.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}

	if _, err := e.svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"q1", "q-en"} {
		if _, err := store.AnswerTarget(ctx, "me", a.ID, q); !errors.Is(err, quiz.ErrFinished) {
			t.Errorf("завершённый тест, %s: %v", q, err)
		}
	}
}

// Подбор: сначала вопросы, на которые реже отвечали; в тесте не больше TopicTestSize.
func TestQuizPrefersUnansweredQuestions(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	var qs, opts string
	opts = `"options":[{"ext_id":"a","text_md":"да","is_correct":true},{"ext_id":"b","text_md":"нет","is_correct":false}]`
	for i := range quiz.TopicTestSize + 5 {
		if i > 0 {
			qs += ","
		}
		qs += `{"ext_id":"big-` + strconv.Itoa(i) + `","topic":"t-db","kind":"single","text_md":"?","explanation_md":".",` + opts + `}`
	}
	fs := quizSeed("Агрегаты?")
	fs["databases/questions.json"].Data = []byte(`[` + qs + `]`)
	e.seed(fs)

	first := e.start(t, "t-db")
	if len(first.Questions) != quiz.TopicTestSize {
		t.Fatalf("вопросов: %d", len(first.Questions))
	}
	for _, q := range first.Questions {
		e.answer(t, first, q.ID, "a")
	}
	if _, err := e.svc.Finish(ctx, "me", first.ID); err != nil {
		t.Fatal(err)
	}
	second := e.start(t, "t-db")
	fresh := 0
	for _, q := range second.Questions {
		if !slices.Contains(ids(first.Questions), q.ID) {
			fresh++
		}
	}
	if fresh != 5 {
		t.Fatalf("во втором тесте все 5 ещё не отвеченных вопросов, а их %d", fresh)
	}
}

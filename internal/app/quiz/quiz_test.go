package quiz_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
)

func q(id, shared string, correct ...string) quiztest.Question {
	return quiztest.Question{Question: quiz.Question{ID: id, Subject: "databases", TopicID: "t", Kind: "single", TextMD: "?",
		SharedID: shared, Options: []quiz.Option{{ID: "a", TextMD: "1"}, {ID: "b", TextMD: "2"}}}, Correct: correct}
}

func TestCorrect(t *testing.T) {
	cases := []struct {
		selected, correct []string
		want              bool
	}{
		{[]string{"a"}, []string{"a"}, true},
		{[]string{"c", "a"}, []string{"a", "c"}, true},
		{[]string{"a"}, []string{"a", "c"}, false},
		{[]string{"a", "b"}, []string{"a"}, false},
		{[]string{"b"}, []string{"a"}, false},
		{nil, []string{"a"}, false},
		{nil, nil, false}, // без ответа — неверно, даже если верных вариантов нет
	}
	for _, c := range cases {
		if got := quiz.Correct(c.selected, c.correct); got != c.want {
			t.Errorf("Correct(%v, %v) = %v", c.selected, c.correct, got)
		}
	}
}

func TestInMistakes(t *testing.T) {
	cases := []struct {
		answered, correct, streak int
		want                      bool
	}{
		{1, 0, 0, true},
		{1, 1, 1, false}, // ошибок не было
		{3, 2, 1, true},  // одного верного подряд мало
		{4, 3, 2, false}, // два подряд — ушёл из списка
	}
	for _, c := range cases {
		if got := quiz.InMistakes(c.answered, c.correct, c.streak); got != c.want {
			t.Errorf("InMistakes(%d, %d, %d) = %v", c.answered, c.correct, c.streak, got)
		}
	}
}

// Вопросы с общим материалом идут подряд, на месте первого вопроса группы; в тесте не больше TopicTestSize.
func TestCreateGroupsSharedMaterial(t *testing.T) {
	var qs []quiztest.Question
	for i := range 12 {
		shared := ""
		switch i % 3 {
		case 1:
			shared = "m1"
		case 2:
			shared = "m2"
		}
		qs = append(qs, q("q"+strconv.Itoa(i), shared, "a"))
	}
	for range 20 { // подбор случайный: проверяем на многих тестах
		st := quiztest.New(quiztest.Topic{ID: "t", Title: "Тема", Questions: qs})
		a, created, err := quiz.New(st).Create(context.Background(), "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"})
		if err != nil || !created || len(a.Questions) != quiz.TopicTestSize || a.Title != "Тест по теме «Тема»" {
			t.Fatalf("тест: %d вопросов, %v, %v", len(a.Questions), created, err)
		}
		seen := map[string]bool{}
		prev := "-"
		for _, q := range a.Questions {
			if q.SharedID != prev && q.SharedID != "" && seen[q.SharedID] {
				t.Fatalf("материал %s встречается не подряд", q.SharedID)
			}
			seen[q.SharedID], prev = true, q.SharedID
		}
	}
}

func TestCreateModes(t *testing.T) {
	svc := quiz.New(quiztest.New(quiztest.Topic{ID: "t", Title: "Тема"}))
	ctx := context.Background()
	for _, mode := range []string{quiz.ModeMistakes, quiz.ModeMixed} {
		if _, _, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: mode}); !errors.Is(err, quiz.ErrUnsupportedMode) {
			t.Errorf("%s: %v", mode, err)
		}
	}
	var bad *quiz.InvalidError
	for _, req := range []quiz.CreateRequest{{Mode: "exam"}, {Mode: ""}, {Mode: quiz.ModeTopic}} {
		if _, _, err := svc.Create(ctx, "me", req); !errors.As(err, &bad) {
			t.Errorf("%+v: %v", req, err)
		}
	}
	if _, _, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"}); !errors.Is(err, quiz.ErrNoQuestions) {
		t.Errorf("пустая тема: %v", err)
	}
	if _, _, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "нет"}); !errors.Is(err, quiz.ErrNotFound) {
		t.Errorf("нет темы: %v", err)
	}
}

func TestStoreErrorsPassThrough(t *testing.T) {
	boom := errors.New("нет базы")
	st := quiztest.New(quiztest.Topic{ID: "t", Title: "Тема", Questions: []quiztest.Question{q("q1", "", "a")}})
	svc := quiz.New(st)
	ctx := context.Background()
	a, _, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	st.Err = boom
	checks := map[string]error{}
	_, _, checks["Create"] = svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"})
	_, checks["Get"] = svc.Get(ctx, "me", a.ID)
	checks["Answer"] = svc.Answer(ctx, "me", a.ID, "q1", []string{"a"})
	_, checks["Finish"] = svc.Finish(ctx, "me", a.ID)
	_, checks["Review"] = svc.Review(ctx, "me", a.ID, true)
	for name, err := range checks {
		if !errors.Is(err, boom) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAnswerValidation(t *testing.T) {
	multi := q("q2", "", "a", "b")
	multi.Kind = "multiple"
	st := quiztest.New(quiztest.Topic{ID: "t", Title: "Тема", Questions: []quiztest.Question{q("q1", "", "a"), multi}})
	svc := quiz.New(st)
	ctx := context.Background()
	a, _, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	var bad *quiz.InvalidError
	for _, sel := range [][]string{{"a", "b"}, {"z"}, slices.Repeat([]string{"a"}, quiz.MaxSelected+1)} {
		if err := svc.Answer(ctx, "me", a.ID, "q1", sel); !errors.As(err, &bad) {
			t.Errorf("q1 %v: %v", sel, err)
		}
	}
	if err := svc.Answer(ctx, "me", a.ID, "q2", []string{"b", "b"}); !errors.As(err, &bad) {
		t.Errorf("повтор варианта: %v", err)
	}
	if err := svc.Answer(ctx, "me", a.ID, "q2", []string{"b", "a"}); err != nil {
		t.Errorf("несколько ответов в multiple: %v", err)
	}
	if err := svc.Answer(ctx, "me", a.ID, "q9", []string{"a"}); !errors.Is(err, quiz.ErrNotFound) {
		t.Errorf("вопрос не из теста: %v", err)
	}
	if err := svc.Answer(ctx, "other", a.ID, "q1", []string{"a"}); !errors.Is(err, quiz.ErrNotFound) {
		t.Errorf("чужой тест: %v", err)
	}
	if _, err := svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Answer(ctx, "me", a.ID, "q1", []string{"a"}); !errors.Is(err, quiz.ErrFinished) {
		t.Errorf("после завершения: %v", err)
	}
}

func TestReviewOnlyMistakes(t *testing.T) {
	st := quiztest.New(quiztest.Topic{ID: "t", Title: "Тема", Questions: []quiztest.Question{q("q1", "", "a"), q("q2", "", "a")}})
	svc := quiz.New(st)
	ctx := context.Background()
	a, _, _ := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"})
	_ = svc.Answer(ctx, "me", a.ID, "q1", []string{"a"})
	if _, err := svc.Review(ctx, "me", a.ID, false); !errors.Is(err, quiz.ErrNotFinished) {
		t.Fatalf("до завершения: %v", err)
	}
	res, err := svc.Finish(ctx, "me", a.ID)
	if err != nil || res.Correct != 1 || res.Total != 2 || res.Accuracy() != 0.5 || res.MistakesAdded != 0 {
		t.Fatalf("итог: %+v, %v", res, err)
	}
	all, _ := svc.Review(ctx, "me", a.ID, false)
	only, _ := svc.Review(ctx, "me", a.ID, true)
	// номер вопроса — его место в тесте, и в «только ошибках» он не меняется
	if len(all) != 2 || len(only) != 1 || only[0].Question.ID != "q2" || all[only[0].Number-1].Question.ID != "q2" {
		t.Fatalf("разбор: %d, только ошибки: %+v", len(all), only)
	}
}

func TestResultZeroTotal(t *testing.T) {
	if (quiz.Result{}).Accuracy() != 0 {
		t.Fatal("пустой итог")
	}
}

// Тесты начинают одновременно многие студенты: подбор не должен делить между запросами
// непотокобезопасный генератор (ловит go test -race).
func TestConcurrentCreate(t *testing.T) {
	var qs []quiztest.Question
	for i := range 30 {
		qs = append(qs, q("q"+strconv.Itoa(i), "", "a"))
	}
	svc := quiz.New(quiztest.New(quiztest.Topic{ID: "t", Title: "Тема", Questions: qs}))
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			if _, _, err := svc.Create(context.Background(), "s"+strconv.Itoa(i), quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t"}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

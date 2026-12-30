package postgres_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
)

func (e quizEnv) practice() *practice.Service {
	return practice.New(postgres.NewStudyStore(e.pool), postgres.NewQuizStore(e.pool))
}

// run начинает тест, отвечает по answers (вопрос → вариант; остальные без ответа) и завершает его.
func (e quizEnv) run(t *testing.T, req quiz.CreateRequest, answers map[string]string) quiz.Attempt {
	t.Helper()
	ctx := context.Background()
	a, created, err := e.svc.Create(ctx, "me", req)
	if err != nil || !created {
		t.Fatalf("%+v: %v, created=%v", req, err, created)
	}
	for q, option := range answers {
		e.answer(t, a, q, option)
	}
	if _, err := e.svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	return a
}

func mistakeIDs(l practice.MistakeList) []string {
	var out []string
	for _, g := range l.Groups {
		for _, topic := range g.Topics {
			for _, q := range topic.Questions {
				out = append(out, q.QuestionID)
			}
		}
	}
	return out
}

// Ошибка попадает в список, работа над ошибками берёт только её, а после двух верных подряд вопрос уходит.
func TestPracticeMistakesFromListToEmpty(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	mistakes := quiz.CreateRequest{Mode: quiz.ModeMistakes}
	if _, _, err := e.svc.Create(ctx, "me", mistakes); !errors.Is(err, quiz.ErrNoQuestions) {
		t.Fatalf("ошибок ещё нет: %v", err)
	}
	topic := quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}
	e.run(t, topic, map[string]string{"q1": "b", "q3": "a"})
	e.run(t, topic, map[string]string{"q1": "b"})

	list, err := e.practice().Mistakes(ctx, "me")
	if err != nil || list.Total != 1 || len(list.Groups) != 1 {
		t.Fatalf("список: %+v, %v", list, err)
	}
	got := list.Groups[0].Topics[0]
	want := practice.Mistake{QuestionID: "q1", TextMD: "Сколько строк?", Subject: "databases", TopicID: "t-db", TopicTitle: "SQL", Mistakes: 2}
	if got.ID != "t-db" || got.Title != "SQL" || got.Questions[0] != want {
		t.Fatalf("ошибка: %+v", got)
	}
	if other, err := e.practice().Mistakes(ctx, "other"); err != nil || other.Total != 0 {
		t.Fatalf("чужие ошибки: %+v, %v", other, err)
	}

	a := e.run(t, mistakes, map[string]string{"q1": "a"})
	if a.Mode != quiz.ModeMistakes || !slices.Equal(ids(a.Questions), []string{"q1"}) {
		t.Fatalf("работа над ошибками: %s %v", a.Mode, ids(a.Questions))
	}
	if l, _ := e.practice().Mistakes(ctx, "me"); l.Total != 1 || l.Groups[0].Topics[0].Questions[0].Streak != 1 {
		t.Fatalf("после одного верного вопрос ещё в списке: %+v", l)
	}
	e.run(t, mistakes, map[string]string{"q1": "a"})
	if sum, err := e.practice().Summary(ctx, "me"); err != nil || sum.MistakesCount != 0 {
		t.Fatalf("после двух верных подряд: %+v, %v", sum, err)
	}
}

// В списке первыми недавние ошибки, в тест первыми идут давние. Выведенный из оборота вопрос пропадает отовсюду.
func TestPracticeMistakesOrderAndRetired(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	topic := quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}
	for _, q := range []string{"q3", "q1", "q2"} {
		e.run(t, topic, map[string]string{q: "b"})
	}
	list, err := e.practice().Mistakes(ctx, "me")
	if got := mistakeIDs(list); err != nil || !slices.Equal(got, []string{"q2", "q1", "q3"}) {
		t.Fatalf("список: %v, %v", got, err)
	}
	one := 1
	a := e.run(t, quiz.CreateRequest{Mode: quiz.ModeMistakes, Count: &one}, nil)
	if got := ids(a.Questions); !slices.Equal(got, []string{"q3"}) {
		t.Fatalf("первой идёт самая давняя ошибка: %v", got)
	}

	fs := quizSeed("Агрегаты?")
	fs["databases/questions.json"].Data = []byte(`[
		{"ext_id":"q1","topic":"t-db","kind":"single","text_md":"Сколько строк?","shared_material":"m-orders",
		 "explanation_md":"Три.","options":[{"ext_id":"a","text_md":"3","is_correct":true},{"ext_id":"b","text_md":"4","is_correct":false}]}]`)
	e.seed(fs)
	list, err = e.practice().Mistakes(ctx, "me")
	if got := mistakeIDs(list); err != nil || !slices.Equal(got, []string{"q1"}) {
		t.Fatalf("выведенные вопросы в списке: %v, %v", got, err)
	}
	if a := e.run(t, quiz.CreateRequest{Mode: quiz.ModeMistakes}, nil); !slices.Equal(ids(a.Questions), []string{"q1"}) {
		t.Fatalf("выведенные вопросы в тесте: %v", ids(a.Questions))
	}
}

func TestPracticeMixedTest(t *testing.T) {
	e := newQuizEnv(t)
	all := e.run(t, quiz.CreateRequest{Mode: quiz.ModeMixed}, nil)
	got := ids(all.Questions)
	slices.Sort(got)
	if all.Title != "Смешанный тест" || !slices.Equal(got, []string{"q-en", "q1", "q2", "q3", "q4"}) {
		t.Fatalf("все предметы: %q %v", all.Title, got)
	}
	two := 2
	en := e.run(t, quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"english"}, Count: &two, WeakBias: true}, nil)
	if got := ids(en.Questions); !slices.Equal(got, []string{"q-en"}) {
		t.Fatalf("только английский: %v", got)
	}
}

func TestPracticeGapsAndWeakTopics(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	topic := quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}
	e.run(t, topic, map[string]string{"q1": "b", "q2": "b", "q3": "a"})
	cell := func() practice.GapTopic {
		t.Helper()
		gaps, err := e.practice().Gaps(ctx, "me")
		if err != nil || len(gaps) != 4 || gaps[3].ID != "databases" || len(gaps[3].Topics) != 2 {
			t.Fatalf("карта: %+v, %v", gaps, err)
		}
		return gaps[3].Topics[0]
	}
	if c := cell(); c.ID != "t-db" || c.Answered != 3 || c.Accuracy != nil {
		t.Fatalf("три ответа — точности ещё нет: %+v", c)
	}
	e.run(t, topic, map[string]string{"q1": "b", "q2": "b"})
	if c := cell(); c.Answered != 5 || c.Accuracy == nil || *c.Accuracy != 0.2 {
		t.Fatalf("пять ответов: %+v", c)
	}
	sum, err := e.practice().Summary(ctx, "me")
	if err != nil || sum.MistakesCount != 2 || len(sum.WeakTopics) != 1 ||
		sum.WeakTopics[0] != (practice.WeakTopic{ID: "t-db", Title: "SQL", Subject: "databases", Accuracy: 0.2}) {
		t.Fatalf("сводка: %+v, %v", sum, err)
	}
}

// Слабая тема для weak_bias и для «карты дыр» — одна и та же, в том числе после вывода вопросов из оборота:
// ответы на выведенные вопросы не учитываются ни там, ни там.
func TestPracticeWeakTopicsIgnoreRetired(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	question := func(id, topic string) string {
		return `{"ext_id":"` + id + `","topic":"` + topic + `","kind":"single","text_md":"?","explanation_md":".",
			"options":[{"ext_id":"a","text_md":"да","is_correct":true},{"ext_id":"b","text_md":"нет","is_correct":false}]}`
	}
	seed := func(old ...string) {
		t.Helper()
		var qs []string
		for _, id := range old {
			qs = append(qs, question(id, "t-db"))
		}
		for _, id := range []string{"n1", "n2", "n3", "n4"} { // новая тема: на неё ещё не отвечали
			qs = append(qs, question(id, "t-empty"))
		}
		fs := quizSeed("?")
		fs["databases/questions.json"].Data = []byte(`[` + strings.Join(qs, ",") + `]`)
		e.seed(fs)
	}
	// weak — слабые темы по «карте дыр» (хаб практики) и сколько вопросов темы t-db попало в mixed с weak_bias
	weak := func() (topics []string, fromOld int) {
		t.Helper()
		sum, err := e.practice().Summary(ctx, "me")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range sum.WeakTopics {
			topics = append(topics, w.ID)
		}
		n := 2
		a := e.run(t, quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"databases"}, Count: &n, WeakBias: true}, nil)
		for _, q := range a.Questions {
			if q.TopicID == "t-db" {
				fromOld++
			}
		}
		return topics, fromOld
	}

	seed("good", "bad1", "bad2")
	for range 5 {
		e.run(t, quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: "t-db"}, map[string]string{"good": "a", "bad1": "b", "bad2": "b"})
	}
	if topics, n := weak(); !slices.Equal(topics, []string{"t-db"}) || n != 1 { // 5 верных из 15
		t.Fatalf("тема слабая: по карте %v, в тесте из неё %d", topics, n)
	}
	seed("good") // bad1 и bad2 пропали из seed и помечены retired_at: остаётся 5 верных из 5
	if topics, n := weak(); len(topics) != 0 || n != 0 {
		t.Fatalf("после вывода вопросов тема не слабая: по карте %v, в тесте из неё %d", topics, n)
	}
}

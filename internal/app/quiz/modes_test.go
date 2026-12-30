package quiz_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
)

// topicOf — тема предмета из n вопросов с id «тема-номер»; верный вариант — a.
func topicOf(subject, id string, n int) quiztest.Topic {
	t := quiztest.Topic{ID: id, Title: id}
	for i := range n {
		qq := q(id+"-"+strconv.Itoa(i), "", "a")
		qq.Subject, qq.TopicID = subject, id
		t.Questions = append(t.Questions, qq)
	}
	return t
}

// pass проходит тест по теме целиком, выбирая во всех вопросах option.
func pass(t *testing.T, svc *quiz.Service, topicID, option string) {
	t.Helper()
	ctx := context.Background()
	a, created, err := svc.Create(ctx, "me", quiz.CreateRequest{Mode: quiz.ModeTopic, TopicID: topicID})
	if err != nil || !created {
		t.Fatalf("тест по теме %s: %v, created=%v", topicID, err, created)
	}
	answerAll(t, svc, a, option)
}

func answerAll(t *testing.T, svc *quiz.Service, a quiz.Attempt, option string) {
	t.Helper()
	for _, q := range a.Questions {
		if err := svc.Answer(context.Background(), "me", a.ID, q.ID, []string{option}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Finish(context.Background(), "me", a.ID); err != nil {
		t.Fatal(err)
	}
}

func start(t *testing.T, svc *quiz.Service, req quiz.CreateRequest) quiz.Attempt {
	t.Helper()
	a, created, err := svc.Create(context.Background(), "me", req)
	if err != nil || !created {
		t.Fatalf("%+v: %v, created=%v", req, err, created)
	}
	return a
}

func num(n int) *int { return &n }

func count(a quiz.Attempt, f func(quiz.Question) bool) int {
	n := 0
	for _, q := range a.Questions {
		if f(q) {
			n++
		}
	}
	return n
}

func TestMistakesTestTakesOnlyMistakes(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "bad", 3), topicOf("algorithms", "good", 3), topicOf("tgo", "new", 3)))
	pass(t, svc, "bad", "b")
	pass(t, svc, "good", "a")

	a := start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMistakes})
	if a.Mode != quiz.ModeMistakes || a.Title != "Работа над ошибками" || len(a.Questions) != 3 {
		t.Fatalf("тест: %s, %q, вопросов %d", a.Mode, a.Title, len(a.Questions))
	}
	if n := count(a, func(q quiz.Question) bool { return q.TopicID == "bad" }); n != 3 {
		t.Fatalf("в тесте не только ошибки: %d из 3", n)
	}
}

// Вопрос уходит из «ошибок» после двух верных ответов подряд; когда ошибок не осталось — ErrNoQuestions.
func TestMistakesLeaveAfterStreak(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "t", 2)))
	pass(t, svc, "t", "b")
	for range quiz.RequiredStreak {
		answerAll(t, svc, start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMistakes}), "a")
	}
	if _, _, err := svc.Create(context.Background(), "me", quiz.CreateRequest{Mode: quiz.ModeMistakes}); !errors.Is(err, quiz.ErrNoQuestions) {
		t.Fatalf("ошибок не осталось: %v", err)
	}
}

func TestMistakesCount(t *testing.T) {
	var topics []quiztest.Topic
	for i := range 4 {
		topics = append(topics, topicOf("databases", "t"+strconv.Itoa(i), quiz.TopicTestSize))
	}
	for _, c := range []struct {
		count *int
		want  int
	}{{nil, quiz.MaxMistakes}, {num(5), 5}, {num(quiz.MaxCount), quiz.MaxMistakes}} {
		svc := quiz.New(quiztest.New(topics...))
		for _, topic := range topics {
			pass(t, svc, topic.ID, "b") // всего 40 ошибок
		}
		if a := start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMistakes, Count: c.count}); len(a.Questions) != c.want {
			t.Errorf("вопросов %d, ожидалось %d", len(a.Questions), c.want)
		}
	}
}

// Когда ошибок больше, чем входит в тест, первыми идут те, на которые не отвечали дольше всего:
// следующий тест берёт остальные, а не те же самые.
func TestMistakesRotate(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "old", 5), topicOf("databases", "recent", 5)))
	pass(t, svc, "old", "b")
	pass(t, svc, "recent", "b")
	for _, want := range []string{"old", "recent"} {
		a := start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMistakes, Count: num(5)})
		if n := count(a, func(q quiz.Question) bool { return q.TopicID == want }); n != 5 {
			t.Fatalf("ожидались вопросы %s, их %d из 5", want, n)
		}
		answerAll(t, svc, a, "b")
	}
}

func TestMixedSubjects(t *testing.T) {
	topics := []quiztest.Topic{topicOf("english", "en", 60), topicOf("tgo", "tgo", 20), topicOf("algorithms", "alg", 20), topicOf("databases", "db", 3)}
	bySubject := func(a quiz.Attempt) map[string]int {
		m := map[string]int{}
		for _, q := range a.Questions {
			m[q.Subject]++
		}
		return m
	}

	a := start(t, quiz.New(quiztest.New(topics...)), quiz.CreateRequest{Mode: quiz.ModeMixed})
	if a.Title != "Смешанный тест" || len(a.Questions) != quiz.MixedTestSize {
		t.Fatalf("%q, вопросов %d", a.Title, len(a.Questions))
	}
	if got := bySubject(a); len(got) != len(content.Subjects) {
		t.Fatalf("без subjects — все предметы: %v", got)
	}

	// поровну, хотя английских вопросов втрое больше
	a = start(t, quiz.New(quiztest.New(topics...)), quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"english", "algorithms"}, Count: num(20)})
	if got := bySubject(a); got["english"] != 10 || got["algorithms"] != 10 {
		t.Fatalf("поровну из выбранных: %v", got)
	}

	// в базах всего 3 вопроса — остальное добирается из другого предмета
	a = start(t, quiz.New(quiztest.New(topics...)), quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"databases", "tgo"}, Count: num(20)})
	if got := bySubject(a); got["databases"] != 3 || got["tgo"] != 17 {
		t.Fatalf("добор: %v", got)
	}

	// вопросов меньше, чем попросили, — берутся все
	a = start(t, quiz.New(quiztest.New(topics...)), quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"databases"}, Count: num(50)})
	if len(a.Questions) != 3 {
		t.Fatalf("все вопросы предмета: %d", len(a.Questions))
	}
}

func TestMixedPrefersUnanswered(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "seen", 10), topicOf("databases", "new", 10)))
	pass(t, svc, "seen", "a")
	a := start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"databases"}, Count: num(10)})
	if n := count(a, func(q quiz.Question) bool { return q.TopicID == "new" }); n != 10 {
		t.Fatalf("новых вопросов %d из 10", n)
	}
}

func TestMixedWeakBias(t *testing.T) {
	build := func() *quiz.Service {
		svc := quiz.New(quiztest.New(topicOf("algorithms", "weak", 10), topicOf("algorithms", "strong", 10),
			topicOf("algorithms", "new", 30), topicOf("databases", "db", 30)))
		pass(t, svc, "weak", "b")
		pass(t, svc, "strong", "a")
		return svc
	}
	weak := func(q quiz.Question) bool { return q.TopicID == "weak" }
	req := quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"algorithms", "databases"}, Count: num(15)}

	if n := count(start(t, build(), req), weak); n != 0 {
		t.Fatalf("без weak_bias новые вопросы раньше: из слабой темы %d", n)
	}
	req.WeakBias = true
	a := start(t, build(), req)
	if n := count(a, weak); n != 8 || len(a.Questions) != 15 {
		t.Fatalf("из слабой темы не меньше половины: %d из %d", n, len(a.Questions))
	}

	// слабых тем нет — обычный смешанный тест
	svc := quiz.New(quiztest.New(topicOf("algorithms", "t", 10)))
	if a := start(t, svc, quiz.CreateRequest{Mode: quiz.ModeMixed, WeakBias: true, Count: num(4)}); len(a.Questions) != 4 {
		t.Fatalf("без слабых тем: %d", len(a.Questions))
	}
}

// Вопросы с общим материалом идут подряд и в новых режимах; вопрос не повторяется.
func TestModesGroupSharedMaterial(t *testing.T) {
	topic := topicOf("databases", "t", 9)
	for i := range topic.Questions {
		topic.Questions[i].SharedID = []string{"", "m1", "m2"}[i%3]
	}
	for range 20 { // порядок случайный: проверяем на многих тестах
		svc := quiz.New(quiztest.New(topic))
		pass(t, svc, "t", "b")
		for _, req := range []quiz.CreateRequest{{Mode: quiz.ModeMistakes}, {Mode: quiz.ModeMixed, WeakBias: true}} {
			a := start(t, svc, req)
			materials, ids := map[string]bool{}, map[string]bool{}
			prev := ""
			for _, q := range a.Questions {
				if q.SharedID != "" && q.SharedID != prev && materials[q.SharedID] {
					t.Fatalf("%s: материал %s не подряд", req.Mode, q.SharedID)
				}
				if ids[q.ID] {
					t.Fatalf("%s: вопрос %s повторяется", req.Mode, q.ID)
				}
				materials[q.SharedID], ids[q.ID], prev = true, true, q.SharedID
			}
			if len(ids) != 9 {
				t.Fatalf("%s: вопросов %d", req.Mode, len(ids))
			}
		}
	}
}

func TestModesValidation(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "t", 3)))
	var bad *quiz.InvalidError
	for _, req := range []quiz.CreateRequest{
		{Mode: quiz.ModeMixed, Count: num(0)},
		{Mode: quiz.ModeMixed, Count: num(quiz.MaxCount + 1)},
		{Mode: quiz.ModeMistakes, Count: num(-1)},
		{Mode: quiz.ModeMixed, Subjects: []string{"databases", "physics"}},
	} {
		if _, _, err := svc.Create(context.Background(), "me", req); !errors.As(err, &bad) {
			t.Errorf("%+v: %v", req, err)
		}
	}
	if _, _, err := svc.Create(context.Background(), "me", quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"tgo"}}); !errors.Is(err, quiz.ErrNoQuestions) {
		t.Errorf("предмет без вопросов: %v", err)
	}
}

// Незавершённый тест режима один: повторный запуск возвращает его, даже если настройки другие.
// topic_id вне режима topic не учитывается.
func TestModesContinueActive(t *testing.T) {
	svc := quiz.New(quiztest.New(topicOf("databases", "t", 5), topicOf("tgo", "g", 5)))
	pass(t, svc, "t", "b")
	for _, mode := range []string{quiz.ModeMistakes, quiz.ModeMixed} {
		a := start(t, svc, quiz.CreateRequest{Mode: mode, TopicID: "t", Count: num(2)})
		b, created, err := svc.Create(context.Background(), "me", quiz.CreateRequest{Mode: mode, Subjects: []string{"tgo"}, Count: num(4)})
		if err != nil || created || b.ID != a.ID || !slices.EqualFunc(a.Questions, b.Questions, func(x, y quiz.Question) bool { return x.ID == y.ID }) {
			t.Errorf("%s: %v, created=%v", mode, err, created)
		}
		// тест завершён — следующий запрос начинает новый
		if _, err := svc.Finish(context.Background(), "me", a.ID); err != nil {
			t.Fatal(err)
		}
		if c, created, err := svc.Create(context.Background(), "me", quiz.CreateRequest{Mode: mode, Count: num(3)}); err != nil || !created || c.ID == a.ID || len(c.Questions) != 3 {
			t.Errorf("%s после завершения: %v, created=%v, вопросов %d", mode, err, created, len(c.Questions))
		}
	}
}

// subjectsStore запоминает, по каким предметам сервис подбирал вопросы.
type subjectsStore struct {
	*quiztest.Store
	subjects []string
}

func (s *subjectsStore) SubjectCandidates(ctx context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error) {
	s.subjects = subjects
	return s.Store.SubjectCandidates(ctx, sessionID, subjects)
}

func TestMixedRemovesDuplicateSubjects(t *testing.T) {
	st := &subjectsStore{Store: quiztest.New(topicOf("databases", "t", 3), topicOf("tgo", "g", 3))}
	req := quiz.CreateRequest{Mode: quiz.ModeMixed, Subjects: []string{"tgo", "databases", "tgo", "databases"}}
	start(t, quiz.New(st), req)
	if !slices.Equal(st.subjects, []string{"tgo", "databases"}) {
		t.Fatalf("предметы: %v", st.subjects)
	}
	if len(req.Subjects) != 4 || req.Subjects[2] != "tgo" {
		t.Fatalf("запрос изменён: %v", req.Subjects)
	}
}

package study_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study/studytest"
)

const sid = "s1"

var ctx = context.Background()

// fixture: две темы алгоритмов (у второй три раздела), одна тема баз данных без разделов.
func fixture() *studytest.Store {
	return studytest.New(
		[]studytest.Topic{
			{ID: "t-sort", Subject: "algorithms", Title: "Сортировки", Position: 1},
			{ID: "t-graph", Subject: "algorithms", Title: "Графы", Position: 2},
			{ID: "t-sql", Subject: "databases", Title: "SQL", Position: 1},
		},
		[]studytest.Section{
			{ID: "s-bubble", TopicID: "t-sort", Title: "Пузырьком", Position: 1, BodyMD: "Соседние элементы меняются местами."},
			{ID: "s-quick", TopicID: "t-sort", Title: "Быстрая", Position: 2, BodyMD: "Опорный элемент делит массив."},
			{ID: "s-merge", TopicID: "t-sort", Title: "Слиянием", Position: 3, BodyMD: "Массив делится пополам."},
			{ID: "s-bfs", TopicID: "t-graph", Title: "Обход в ширину", Position: 1, BodyMD: "Очередь вершин."},
		})
}

type xpRewards struct {
	calls int
	err   error
}

func (r *xpRewards) SectionStudied(context.Context, string, time.Time) (int, error) {
	r.calls++
	return 10, r.err
}

func TestAccuracyNeedsEnoughAnswers(t *testing.T) {
	if a := (study.Answers{Answered: study.MinAnswers - 1, Correct: 4}).Accuracy(); a != nil {
		t.Fatalf("при %d ответах точность должна быть null, а не %v", study.MinAnswers-1, *a)
	}
	a := (study.Answers{Answered: 8, Correct: 6}).Accuracy()
	if a == nil || *a != 0.75 {
		t.Fatalf("точность 6/8: %v", a)
	}
}

func TestTopicStatus(t *testing.T) {
	cases := []struct {
		name          string
		total, done   int
		answ, correct int
		want          study.Status
	}{
		{"ничего", 3, 0, 0, 0, study.NotStarted},
		{"тема без разделов", 0, 0, 0, 0, study.NotStarted},
		{"изучен один раздел", 3, 1, 0, 0, study.InProgress},
		{"были ответы", 3, 0, 2, 2, study.InProgress},
		{"всё изучено", 3, 3, 0, 0, study.Done},
		{"всё изучено, точность хорошая", 3, 3, 10, 9, study.Done},
		{"дыра важнее «изучено»", 3, 3, 10, 4, study.Gap},
		{"дыра без изученных разделов", 3, 0, 5, 2, study.Gap},
		{"мало ответов — не дыра", 3, 0, 4, 0, study.InProgress},
		{"ровно на пороге — не дыра", 3, 0, 10, 5, study.InProgress},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			st := studytest.New([]studytest.Topic{{ID: "t", Subject: "algorithms", Title: "T", Position: 1}}, nil)
			for i := range c.total {
				st.SectionList = append(st.SectionList, studytest.Section{ID: string(rune('a' + i)), TopicID: "t", Title: "S", Position: i + 1, BodyMD: "."})
			}
			for i := range c.done {
				if _, err := st.MarkStudied(ctx, sid, string(rune('a'+i)), true, time.Now()); err != nil {
					t.Fatal(err)
				}
			}
			st.AddAnswers(sid, "t", c.answ, c.correct)
			topics, err := study.New(st, nil).Topics(ctx, sid, "algorithms")
			if err != nil {
				t.Fatal(err)
			}
			if topics[0].Status != c.want {
				t.Fatalf("статус %q, ожидался %q", topics[0].Status, c.want)
			}
		})
	}
}

func TestSubjects(t *testing.T) {
	st := fixture()
	svc := study.New(st, nil)
	for _, s := range []string{"s-bubble", "s-quick", "s-merge"} {
		if _, err := svc.MarkStudied(ctx, sid, s, true); err != nil {
			t.Fatal(err)
		}
	}
	st.AddAnswers(sid, "t-sort", 4, 3)
	st.AddAnswers(sid, "t-graph", 2, 1)
	st.AddLooseAnswers(sid, "english", 3, 3) // без темы, но в точность предмета входит
	st.AddLooseAnswers(sid, "english", 3, 0)
	st.AddAnswers("другая-сессия", "t-sql", 50, 50)

	subjects, err := svc.Subjects(ctx, sid)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"english", "tgo", "algorithms", "databases"}
	if len(subjects) != len(ids) {
		t.Fatalf("предметов %d, а должно быть четыре всегда", len(subjects))
	}
	for i, s := range subjects {
		if s.ID != ids[i] || s.Title == "" {
			t.Fatalf("предмет %d: %+v", i, s)
		}
	}
	alg, en, db := subjects[2], subjects[0], subjects[3]
	if alg.TopicsTotal != 2 || alg.TopicsDone != 1 {
		t.Fatalf("алгоритмы: тем %d, изучено %d", alg.TopicsTotal, alg.TopicsDone)
	}
	if alg.Accuracy == nil || *alg.Accuracy != 4.0/6 {
		t.Fatalf("точность алгоритмов по обеим темам: %v", alg.Accuracy)
	}
	if en.TopicsTotal != 0 || en.Accuracy == nil || *en.Accuracy != 0.5 {
		t.Fatalf("английский: %+v", en)
	}
	if db.Accuracy != nil {
		t.Fatal("ответы другой сессии попали в точность")
	}
}

func TestTopicsOfUnknownSubject(t *testing.T) {
	_, err := study.New(fixture(), nil).Topics(ctx, sid, "physics")
	if !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("ошибка %v", err)
	}
	topics, err := study.New(fixture(), nil).Topics(ctx, sid, "tgo")
	if err != nil || len(topics) != 0 {
		t.Fatalf("у предмета без тем — пустой список: %v, %v", topics, err)
	}
}

func TestTopicContinue(t *testing.T) {
	svc := study.New(fixture(), nil)
	d, err := svc.Topic(ctx, sid, "t-sort")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Sections) != 3 || d.ContinueSectionID != "s-bubble" || d.Status != study.NotStarted {
		t.Fatalf("новая тема: %+v", d)
	}
	mustMark(t, svc, "s-bubble", true)
	mustMark(t, svc, "s-merge", true)
	if d, _ = svc.Topic(ctx, sid, "t-sort"); d.ContinueSectionID != "s-quick" || d.SectionsDone != 2 {
		t.Fatalf("продолжить с первого неизученного: %+v", d)
	}
	mustMark(t, svc, "s-quick", true)
	if d, _ = svc.Topic(ctx, sid, "t-sort"); d.ContinueSectionID != "" || d.Status != study.Done {
		t.Fatalf("всё изучено: %+v", d)
	}
	if _, err := svc.Topic(ctx, sid, "t-none"); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет темы: %v", err)
	}
}

func TestSectionNeighbours(t *testing.T) {
	svc := study.New(fixture(), nil)
	mustMark(t, svc, "s-quick", true)
	cases := map[string][2]string{
		"s-bubble": {"", "s-quick"},
		"s-quick":  {"s-bubble", "s-merge"},
		"s-merge":  {"s-quick", ""},
		"s-bfs":    {"", ""},
	}
	for id, want := range cases {
		s, err := svc.Section(ctx, sid, id)
		if err != nil {
			t.Fatal(err)
		}
		if s.PrevID != want[0] || s.NextID != want[1] {
			t.Errorf("%s: соседи %q и %q, ожидались %q и %q", id, s.PrevID, s.NextID, want[0], want[1])
		}
	}
	s, _ := svc.Section(ctx, sid, "s-quick")
	if !s.Studied || s.TopicID != "t-sort" || s.Subject != "algorithms" || len(s.TOC) != 3 || !s.TOC[1].Studied || s.TOC[0].Studied {
		t.Fatalf("урок: %+v", s)
	}
	if _, err := svc.Section(ctx, sid, "s-none"); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет раздела: %v", err)
	}
}

func TestStudiedAwardsXPOnce(t *testing.T) {
	r := &xpRewards{}
	svc := study.New(fixture(), r)
	steps := []struct {
		studied bool
		xp      int
	}{
		{true, 10}, // первая отметка
		{true, 0},  // повтор
		{false, 0}, // сняли
		{false, 0},
		{true, 0}, // поставили снова — XP уже был
	}
	for i, s := range steps {
		xp, err := svc.MarkStudied(ctx, sid, "s-quick", s.studied)
		if err != nil {
			t.Fatal(err)
		}
		if xp != s.xp {
			t.Fatalf("шаг %d: XP %d, ожидался %d", i, xp, s.xp)
		}
	}
	if r.calls != 1 {
		t.Fatalf("начислений %d", r.calls)
	}
	if _, err := svc.MarkStudied(ctx, sid, "s-none", true); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет раздела: %v", err)
	}
	if xp, _ := svc.MarkStudied(ctx, "другая-сессия", "s-quick", true); xp != 10 {
		t.Fatalf("у другой сессии своя первая отметка: %d", xp)
	}
}

func TestStudiedWithoutRewards(t *testing.T) {
	xp, err := study.New(fixture(), nil).MarkStudied(ctx, sid, "s-quick", true)
	if err != nil || xp != 0 {
		t.Fatalf("без геймификации XP 0: %d, %v", xp, err)
	}
}

func TestStoreErrorsPassThrough(t *testing.T) {
	st := fixture()
	st.Err = errors.New("база недоступна")
	svc := study.New(st, nil)
	checks := map[string]error{}
	_, checks["Subjects"] = svc.Subjects(ctx, sid)
	_, checks["Topics"] = svc.Topics(ctx, sid, "algorithms")
	_, checks["Topic"] = svc.Topic(ctx, sid, "t-sort")
	_, checks["Section"] = svc.Section(ctx, sid, "s-quick")
	_, checks["MarkStudied"] = svc.MarkStudied(ctx, sid, "s-quick", true)
	_, checks["Search"] = svc.Search(ctx, "массив", 5)
	for name, err := range checks {
		if !errors.Is(err, st.Err) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func mustMark(t *testing.T, svc *study.Service, section string, studied bool) {
	t.Helper()
	if _, err := svc.MarkStudied(ctx, sid, section, studied); err != nil {
		t.Fatal(err)
	}
}

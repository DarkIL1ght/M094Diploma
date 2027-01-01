package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres/pgtest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// studySeed: две темы алгоритмов (во второй один раздел), английский без тем у вопросов.
func studySeed(sortBody string) fstest.MapFS {
	q := func(id, topic string) string {
		return `{"ext_id":"` + id + `","topic":"` + topic + `","kind":"single","text_md":"?","explanation_md":".",
			"options":[{"ext_id":"a","text_md":"1","is_correct":true},{"ext_id":"b","text_md":"2","is_correct":false}]}`
	}
	return fstest.MapFS{
		"algorithms/topics.json": {Data: []byte(`[
			{"ext_id":"t-sort","title":"Сортировки","position":1},
			{"ext_id":"t-graph","title":"Графы","position":2}]`)},
		"algorithms/sections.json": {Data: []byte(`[
			{"ext_id":"s-merge","topic":"t-sort","title":"Слиянием","position":3,"body_md":"Делим пополам."},
			{"ext_id":"s-bubble","topic":"t-sort","title":"Пузырьком","position":1,"body_md":"` + sortBody + `"},
			{"ext_id":"s-quick","topic":"t-sort","title":"Быстрая","position":2,"body_md":"Опорный элемент."},
			{"ext_id":"s-bfs","topic":"t-graph","title":"В ширину","position":1,"body_md":"Очередь."}]`)},
		"algorithms/questions.json": {Data: []byte(`[` + q("q-s1", "t-sort") + `,` + q("q-s2", "t-sort") + `,` + q("q-g1", "t-graph") + `]`)},
		"english/questions.json":    {Data: []byte(`[` + q("q-en", "") + `]`)},
	}
}

type studyEnv struct {
	pool *pgxpool.Pool
	st   *postgres.StudyStore
	seed func(fstest.MapFS)
}

func newStudyEnv(t *testing.T) studyEnv {
	t.Helper()
	pool := pgtest.NewPool(t)
	cs := postgres.NewContentStore(pool)
	env := studyEnv{pool: pool, st: postgres.NewStudyStore(pool), seed: func(fs fstest.MapFS) { load(t, cs, fs) }}
	env.seed(studySeed("Соседи меняются."))
	ss := postgres.NewSessionStore(pool)
	for _, id := range []string{"me", "other"} {
		if err := ss.CreateSession(context.Background(), session.Session{ID: id, DisplayName: "Ник", CreatedAt: time.Now()}, session.HashToken(id)); err != nil {
			t.Fatal(err)
		}
	}
	return env
}

// answer записывает счётчики ответов пользователя на вопрос — так их будет вести B-06.
func (e studyEnv) answer(t *testing.T, sessionID, question string, answered, correct int) {
	t.Helper()
	_, err := e.pool.Exec(context.Background(), `
		insert into question_progress (session_id, question_id, answered, correct, correct_streak, last_answered_at)
		select $1, id, $3, $4, 0, now() from questions where ext_id = $2`, sessionID, question, answered, correct)
	if err != nil {
		t.Fatal(err)
	}
}

// mark ставит или снимает отметку; true — отметка первая: за неё начислен XP.
func (e studyEnv) mark(t *testing.T, sessionID, section string, studied bool) bool {
	t.Helper()
	xp, err := e.st.MarkStudied(context.Background(), sessionID, section, studied, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return xp > 0
}

func TestStudyTopicsWithProgress(t *testing.T) {
	ctx := context.Background()
	e := newStudyEnv(t)
	e.mark(t, "me", "s-bubble", true)
	e.mark(t, "me", "s-quick", true)
	e.mark(t, "me", "s-quick", false)
	e.mark(t, "other", "s-merge", true)
	e.answer(t, "me", "q-s1", 4, 3)
	e.answer(t, "me", "q-s2", 2, 0)
	e.answer(t, "me", "q-en", 7, 7)
	e.answer(t, "other", "q-g1", 9, 9)

	all, err := e.st.Topics(ctx, "me", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []study.TopicRow{
		{ID: "t-sort", Subject: "algorithms", Title: "Сортировки", Position: 1, SectionsTotal: 3, SectionsDone: 1,
			Answers: study.Answers{Answered: 6, Correct: 3}},
		{ID: "t-graph", Subject: "algorithms", Title: "Графы", Position: 2, SectionsTotal: 1},
	}
	if len(all) != 2 || all[0] != want[0] || all[1] != want[1] {
		t.Fatalf("темы:\n%+v\nожидалось\n%+v", all, want)
	}
	if none, err := e.st.Topics(ctx, "me", "english"); err != nil || len(none) != 0 {
		t.Fatalf("у английского тем нет: %v, %v", none, err)
	}
	if one, _ := e.st.Topics(ctx, "me", "algorithms"); len(one) != 2 {
		t.Fatalf("по предмету: %v", one)
	}

	got, err := e.st.Topic(ctx, "me", "t-sort")
	if err != nil || got != want[0] {
		t.Fatalf("тема: %+v, %v", got, err)
	}
	if _, err := e.st.Topic(ctx, "me", "t-none"); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет темы: %v", err)
	}

	answers, err := e.st.SubjectAnswers(ctx, "me")
	if err != nil {
		t.Fatal(err)
	}
	if len(answers) != 2 || answers["algorithms"] != (study.Answers{Answered: 6, Correct: 3}) ||
		answers["english"] != (study.Answers{Answered: 7, Correct: 7}) {
		t.Fatalf("ответы по предметам: %+v", answers)
	}
}

func TestStudySections(t *testing.T) {
	ctx := context.Background()
	e := newStudyEnv(t)
	e.mark(t, "me", "s-quick", true)

	refs, err := e.st.Sections(ctx, "me", "t-sort")
	if err != nil {
		t.Fatal(err)
	}
	want := []study.SectionRef{
		{ID: "s-bubble", Title: "Пузырьком", Position: 1},
		{ID: "s-quick", Title: "Быстрая", Position: 2, Studied: true},
		{ID: "s-merge", Title: "Слиянием", Position: 3},
	}
	if len(refs) != 3 || refs[0] != want[0] || refs[1] != want[1] || refs[2] != want[2] {
		t.Fatalf("разделы по порядку: %+v", refs)
	}
	if refs, _ := e.st.Sections(ctx, "other", "t-sort"); refs[1].Studied {
		t.Fatal("отметка другой сессии")
	}

	sec, err := e.st.Section(ctx, "me", "s-quick")
	wantSec := study.SectionRow{ID: "s-quick", TopicID: "t-sort", Subject: "algorithms", Title: "Быстрая", Position: 2,
		BodyMD: "Опорный элемент.", Studied: true}
	if err != nil || sec != wantSec {
		t.Fatalf("раздел: %+v, %v", sec, err)
	}
	if _, err := e.st.Section(ctx, "me", "s-none"); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет раздела: %v", err)
	}
}

func TestStudyMarkFirstTimeOnly(t *testing.T) {
	e := newStudyEnv(t)
	steps := []struct {
		studied, first bool
	}{
		{true, true},
		{true, false},
		{false, false},
		{false, false},
		{true, false}, // поставили снова: строка уже есть, XP был
	}
	for i, s := range steps {
		if first := e.mark(t, "me", "s-bubble", s.studied); first != s.first {
			t.Fatalf("шаг %d: first = %v", i, first)
		}
	}
	if !e.mark(t, "other", "s-bubble", true) {
		t.Fatal("у другой сессии своя первая отметка")
	}
	if _, err := e.st.MarkStudied(context.Background(), "me", "s-none", true, time.Now()); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет раздела: %v", err)
	}
	if _, err := e.st.MarkStudied(context.Background(), "me", "s-none", false, time.Now()); !errors.Is(err, study.ErrNotFound) {
		t.Fatalf("нет раздела (снятие): %v", err)
	}
	// снятие отметки, которой не было, строку не создаёт: иначе потом не начислился бы XP
	e.mark(t, "me", "s-quick", false)
	if !e.mark(t, "me", "s-quick", true) {
		t.Fatal("первая отметка после снятия несуществующей")
	}
}

func TestStudyMarkConcurrentFirstOnce(t *testing.T) {
	e := newStudyEnv(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	firsts := 0
	for range 8 {
		wg.Go(func() {
			xp, err := e.st.MarkStudied(context.Background(), "me", "s-merge", true, time.Now())
			if err != nil {
				t.Error(err)
				return
			}
			if xp > 0 {
				mu.Lock()
				firsts++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if firsts != 1 {
		t.Fatalf("первых отметок %d, а XP начисляется за одну", firsts)
	}
}

func TestStudyRetiredContentIsHidden(t *testing.T) {
	ctx := context.Background()
	e := newStudyEnv(t)
	e.answer(t, "me", "q-g1", 5, 5)
	e.answer(t, "me", "q-s1", 5, 1)
	// новый seed без темы графов, раздела «Слиянием» и вопроса q-s1
	fs := studySeed("Соседи меняются.")
	fs["algorithms/topics.json"] = &fstest.MapFile{Data: []byte(`[{"ext_id":"t-sort","title":"Сортировки","position":1}]`)}
	fs["algorithms/sections.json"] = &fstest.MapFile{Data: []byte(`[
		{"ext_id":"s-bubble","topic":"t-sort","title":"Пузырьком","position":1,"body_md":"Соседи меняются."},
		{"ext_id":"s-quick","topic":"t-sort","title":"Быстрая","position":2,"body_md":"Опорный элемент."}]`)}
	fs["algorithms/questions.json"] = &fstest.MapFile{Data: []byte(`[{"ext_id":"q-s2","topic":"t-sort","kind":"single","text_md":"?","explanation_md":".",
		"options":[{"ext_id":"a","text_md":"1","is_correct":true},{"ext_id":"b","text_md":"2","is_correct":false}]}]`)}
	e.seed(fs)

	topics, _ := e.st.Topics(ctx, "me", "")
	if len(topics) != 1 || topics[0].SectionsTotal != 2 || topics[0].Answers.Answered != 0 {
		t.Fatalf("выведенное не считается: %+v", topics)
	}
	if answers, _ := e.st.SubjectAnswers(ctx, "me"); len(answers) != 0 {
		t.Fatalf("ответы на выведенные вопросы: %+v", answers)
	}
	for _, f := range []func() error{
		func() error { _, err := e.st.Topic(ctx, "me", "t-graph"); return err },
		func() error { _, err := e.st.Section(ctx, "me", "s-merge"); return err },
		func() error { _, err := e.st.Section(ctx, "me", "s-bfs"); return err },
		func() error { _, err := e.st.MarkStudied(ctx, "me", "s-merge", true, time.Now()); return err },
	} {
		if err := f(); !errors.Is(err, study.ErrNotFound) {
			t.Fatalf("выведенное должно быть «не найдено»: %v", err)
		}
	}
	if refs, _ := e.st.Sections(ctx, "me", "t-graph"); len(refs) != 0 {
		t.Fatalf("разделы выведенной темы: %+v", refs)
	}
}

func TestStudySearchDocsAndVersion(t *testing.T) {
	ctx := context.Background()
	e := newStudyEnv(t)
	docs, err := e.st.SearchDocs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	order := []string{"s-bubble", "s-quick", "s-merge", "s-bfs"}
	if len(docs) != len(order) {
		t.Fatalf("%+v", docs)
	}
	for i, d := range docs {
		if d.SectionID != order[i] {
			t.Fatalf("порядок учебника: %d — %s", i, d.SectionID)
		}
	}
	want := study.Doc{SectionID: "s-bubble", Title: "Пузырьком", BodyMD: "Соседи меняются.", TopicID: "t-sort",
		TopicTitle: "Сортировки", Subject: "algorithms"}
	if docs[0] != want {
		t.Fatalf("%+v", docs[0])
	}

	v1, err := e.st.ContentVersion(ctx)
	if err != nil || len(v1) != 32 {
		t.Fatalf("версия %q, %v", v1, err)
	}
	e.seed(studySeed("Соседи меняются."))
	if v, _ := e.st.ContentVersion(ctx); v != v1 {
		t.Fatal("тот же seed — та же версия")
	}
	e.seed(studySeed("Соседние элементы меняются местами."))
	if v, _ := e.st.ContentVersion(ctx); v == v1 {
		t.Fatal("текст раздела изменился, а версия нет")
	}
}

func TestStudyEmptyContent(t *testing.T) {
	ctx := context.Background()
	st := postgres.NewStudyStore(pgtest.NewPool(t))
	if v, err := st.ContentVersion(ctx); err != nil || v != "" {
		t.Fatalf("пустая база: %q, %v", v, err)
	}
	if docs, err := st.SearchDocs(ctx); err != nil || len(docs) != 0 {
		t.Fatalf("%v, %v", docs, err)
	}
	if topics, err := st.Topics(ctx, "nobody", ""); err != nil || len(topics) != 0 {
		t.Fatalf("%v, %v", topics, err)
	}
}

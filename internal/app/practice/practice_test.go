package practice_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study/studytest"
)

type mistakes struct {
	list []practice.Mistake
	err  error
}

func (m mistakes) Mistakes(_ context.Context, sessionID string) ([]practice.Mistake, error) {
	if sessionID != "me" {
		return nil, m.err
	}
	return m.list, m.err
}

func topics() *studytest.Store {
	st := studytest.New([]studytest.Topic{
		{ID: "sort", Subject: "algorithms", Title: "Сортировки", Position: 1},
		{ID: "graphs", Subject: "algorithms", Title: "Графы", Position: 2},
		{ID: "sql", Subject: "databases", Title: "SQL", Position: 1},
		{ID: "tense", Subject: "english", Title: "Времена", Position: 1},
	}, nil)
	st.AddAnswers("me", "sort", 10, 4)
	st.AddAnswers("me", "graphs", 5, 0)
	st.AddAnswers("me", "sql", 4, 0)    // мало ответов — точности нет
	st.AddAnswers("me", "tense", 10, 5) // ровно порог — не слабая
	return st
}

func TestSummary(t *testing.T) {
	svc := practice.New(topics(), mistakes{list: make([]practice.Mistake, 3)})
	got, err := svc.Summary(context.Background(), "me")
	want := practice.Summary{MistakesCount: 3, WeakTopics: []practice.WeakTopic{
		{ID: "graphs", Title: "Графы", Subject: "algorithms", Accuracy: 0},
		{ID: "sort", Title: "Сортировки", Subject: "algorithms", Accuracy: 0.4},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("сводка: %+v, %v", got, err)
	}
}

func TestMistakesGrouped(t *testing.T) {
	m := func(id, subject, topic, title string) practice.Mistake {
		return practice.Mistake{QuestionID: id, Subject: subject, TopicID: topic, TopicTitle: title, Mistakes: 1}
	}
	d1, a1, a2, a3, e1 := m("d1", "databases", "sql", "SQL"), m("a1", "algorithms", "sort", "Сортировки"),
		m("a2", "algorithms", "sort", "Сортировки"), m("a3", "algorithms", "graphs", "Графы"), m("e1", "english", "", "")
	d2 := m("d2", "databases", "", "") // тоже без темы, но в другом предмете
	got, err := practice.New(topics(), mistakes{list: []practice.Mistake{d1, a1, a2, a3, e1, d2}}).Mistakes(context.Background(), "me")
	// предметы — в порядке КТ, темы и вопросы — в порядке хранилища
	want := practice.MistakeList{Total: 6, Groups: []practice.MistakeGroup{
		{Subject: "english", Topics: []practice.MistakeTopic{{ID: "", Title: "Без темы", Questions: []practice.Mistake{e1}}}},
		{Subject: "algorithms", Topics: []practice.MistakeTopic{
			{ID: "sort", Title: "Сортировки", Questions: []practice.Mistake{a1, a2}},
			{ID: "graphs", Title: "Графы", Questions: []practice.Mistake{a3}}}},
		{Subject: "databases", Topics: []practice.MistakeTopic{{ID: "sql", Title: "SQL", Questions: []practice.Mistake{d1}},
			{ID: "", Title: "Без темы", Questions: []practice.Mistake{d2}}}},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("ошибки: %+v, %v", got, err)
	}
}

func TestGaps(t *testing.T) {
	got, err := practice.New(topics(), mistakes{}).Gaps(context.Background(), "me")
	acc := func(v float64) *float64 { return &v }
	want := []practice.GapSubject{ // всегда четыре предмета, даже без тем
		{ID: "english", Title: "Иностранный язык", Topics: []practice.GapTopic{{ID: "tense", Title: "Времена", Accuracy: acc(0.5), Answered: 10}}},
		{ID: "tgo", Title: "ТГО"},
		{ID: "algorithms", Title: "Алгоритмы и структуры данных", Topics: []practice.GapTopic{
			{ID: "sort", Title: "Сортировки", Accuracy: acc(0.4), Answered: 10},
			{ID: "graphs", Title: "Графы", Accuracy: acc(0), Answered: 5}}},
		{ID: "databases", Title: "Базы данных", Topics: []practice.GapTopic{{ID: "sql", Title: "SQL", Answered: 4}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("карта: %+v, %v", got, err)
	}
}

func TestStoreErrors(t *testing.T) {
	boom, ctx := errors.New("нет базы"), context.Background()
	broken := topics()
	broken.Err = boom
	errs := map[string]error{}
	_, errs["Summary: темы"] = practice.New(broken, mistakes{}).Summary(ctx, "me")
	_, errs["Summary: ошибки"] = practice.New(topics(), mistakes{err: boom}).Summary(ctx, "me")
	_, errs["Mistakes"] = practice.New(topics(), mistakes{err: boom}).Mistakes(ctx, "me")
	_, errs["Gaps"] = practice.New(broken, mistakes{}).Gaps(ctx, "me")
	for name, err := range errs {
		if !errors.Is(err, boom) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

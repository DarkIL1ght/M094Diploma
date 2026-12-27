package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/memstore"
	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study/studytest"
)

type practiceMistakes []practice.Mistake

func (m practiceMistakes) Mistakes(context.Context, string) ([]practice.Mistake, error) {
	return m, nil
}

func newPracticeServer(t *testing.T, topics *studytest.Store, list ...practice.Mistake) (*httptest.Server, *http.Client, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	srv := httptest.NewServer(NewRouter(testLogger(&logs), Deps{
		Sessions: session.New(memstore.New()),
		Practice: practice.New(topics, practiceMistakes(list)),
	}))
	t.Cleanup(srv.Close)
	c := browser(t)
	call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil)
	return srv, c, &logs
}

func TestPracticeRoutesFollowContract(t *testing.T) {
	topics := studytest.New([]studytest.Topic{
		{ID: "topic-graphs", Subject: "algorithms", Title: "Графы", Position: 1},
		{ID: "topic-dp", Subject: "algorithms", Title: "Динамическое программирование", Position: 2},
	}, nil)
	srv, c, _ := newPracticeServer(t, topics,
		practice.Mistake{QuestionID: "q-120", TextMD: "Сложность?", Subject: "algorithms", TopicID: "topic-graphs", TopicTitle: "Графы", Mistakes: 2, Streak: 1},
		practice.Mistake{QuestionID: "q-en", TextMD: "Why?", Subject: "algorithms", Mistakes: 1})
	getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/gaps", "", http.StatusOK) // сессия известна хранилищу
	topics.AddAnswers(topics.LastSession, "topic-graphs", 8, 2)

	sum := getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/summary", "", http.StatusOK)
	hasKeys(t, "PracticeSummary", sum, "mistakes_count", "weak_topics_count", "weak_topics")
	weak := items(t, sum, "weak_topics")
	if sum["mistakes_count"] != 2.0 || sum["weak_topics_count"] != 1.0 || len(weak) != 1 {
		t.Fatalf("сводка: %v", sum)
	}
	if w := hasKeys(t, "weak_topic", weak[0], "topic_id", "title", "subject", "accuracy"); w["topic_id"] != "topic-graphs" || w["accuracy"] != 0.25 {
		t.Fatalf("слабая тема: %v", w)
	}

	list := getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/mistakes", "", http.StatusOK)
	hasKeys(t, "Mistakes", list, "total", "required_streak", "groups")
	if list["total"] != 2.0 || list["required_streak"] != 2.0 {
		t.Fatalf("ошибки: %v", list)
	}
	group := hasKeys(t, "group", items(t, list, "groups")[0], "subject", "topics")
	byTopic := items(t, group, "topics")
	first := hasKeys(t, "topic", byTopic[0], "topic_id", "title", "questions")
	q := hasKeys(t, "question", items(t, first, "questions")[0], "question_id", "text_md", "mistakes_count", "correct_streak")
	if group["subject"] != "algorithms" || first["topic_id"] != "topic-graphs" || q["question_id"] != "q-120" || q["mistakes_count"] != 2.0 || q["correct_streak"] != 1.0 {
		t.Fatalf("группа: %v", group)
	}
	if loose := byTopic[1].(map[string]any); loose["topic_id"] != nil || loose["title"] != "Без темы" {
		t.Fatalf("вопрос без темы: %v", loose)
	}

	gaps := getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/gaps", "", http.StatusOK)
	hasKeys(t, "Gaps", gaps, "weak_threshold", "min_answers", "subjects")
	subjects := items(t, gaps, "subjects")
	if gaps["weak_threshold"] != 0.5 || gaps["min_answers"] != 5.0 || len(subjects) != 4 {
		t.Fatalf("карта: %v", gaps)
	}
	for _, s := range subjects {
		m := hasKeys(t, "subject", s, "subject", "title", "topics")
		cells := items(t, m, "topics") // без тем — [], а не null
		if m["subject"] != "algorithms" {
			continue
		}
		g := hasKeys(t, "topic", cells[0], "id", "title", "accuracy", "answered")
		dp := cells[1].(map[string]any)
		if g["accuracy"] != 0.25 || g["answered"] != 8.0 || dp["accuracy"] != nil || dp["answered"] != 0.0 {
			t.Fatalf("клетки: %v", cells)
		}
	}
}

// Новый пользователь: пустые списки, а не null.
func TestPracticeEmpty(t *testing.T) {
	srv, c, _ := newPracticeServer(t, studytest.New(nil, nil))
	if l := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/summary", "", http.StatusOK), "weak_topics"); len(l) != 0 {
		t.Fatalf("слабые темы: %v", l)
	}
	if l := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/practice/mistakes", "", http.StatusOK), "groups"); len(l) != 0 {
		t.Fatalf("ошибки: %v", l)
	}
}

func TestPracticeAccess(t *testing.T) {
	topics := studytest.New(nil, nil)
	srv, c, logs := newPracticeServer(t, topics)
	anon := browser(t)
	paths := []string{"/api/practice/summary", "/api/practice/mistakes", "/api/practice/gaps"}
	for _, path := range paths {
		if v := getJSON(t, anon, http.MethodGet, srv.URL+path, "", http.StatusUnauthorized); v["code"] != "no_session" {
			t.Errorf("%s без сессии: %v", path, v)
		}
		if resp, _ := call(t, c, http.MethodPost, srv.URL+path, "", nil); resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: %d", path, resp.StatusCode)
		}
	}
	topics.Err = errors.New("база недоступна")
	if v := getJSON(t, c, http.MethodGet, srv.URL+paths[0], "", http.StatusInternalServerError); v["code"] != "internal" {
		t.Errorf("ошибка хранилища: %v", v)
	}
	if !strings.Contains(logs.String(), "база недоступна") {
		t.Error("ошибка хранилища не попала в журнал")
	}
}

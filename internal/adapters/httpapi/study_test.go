package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/memstore"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study/studytest"
)

type tenXP struct{}

func (tenXP) SectionStudied(context.Context, string, time.Time) (int, error) { return 10, nil }

func studyContent() *studytest.Store {
	return studytest.New(
		[]studytest.Topic{
			{ID: "topic-sorting", Subject: "algorithms", Title: "Сортировки", Position: 1},
			{ID: "topic-sql", Subject: "databases", Title: "SQL", Position: 1},
		},
		[]studytest.Section{
			{ID: "section-bubble", TopicID: "topic-sorting", Title: "Сортировка пузырьком", Position: 1, BodyMD: "Соседние элементы меняются."},
			{ID: "section-quicksort", TopicID: "topic-sorting", Title: "Быстрая сортировка", Position: 2, BodyMD: "Алгоритм выбирает **опорный элемент**."},
			{ID: "section-select", TopicID: "topic-sql", Title: "SELECT", Position: 1, BodyMD: "Выборка строк."},
		})
}

// newStudyServer — сервер с сессиями в памяти и «Учёбой» на store, и клиент с уже полученной сессией.
func newStudyServer(t *testing.T, store study.Store) (*httptest.Server, *http.Client, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	srv := httptest.NewServer(NewRouter(testLogger(&logs), Deps{
		Sessions: session.New(memstore.New()),
		Study:    study.New(store, tenXP{}),
	}))
	t.Cleanup(srv.Close)
	c := browser(t)
	if resp, _ := call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("сессия: %d", resp.StatusCode)
	}
	return srv, c, &logs
}

// getJSON выполняет запрос и разбирает ответ; код ответа должен совпасть.
func getJSON(t *testing.T, c *http.Client, method, url, body string, status int) map[string]any {
	t.Helper()
	resp, b := call(t, c, method, url, body, nil)
	if resp.StatusCode != status {
		t.Fatalf("%s %s: %d, ожидался %d: %s", method, url, resp.StatusCode, status, b)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type %q", ct)
	}
	var v map[string]any
	decode(t, b, &v)
	return v
}

// hasKeys проверяет, что у объекта ровно эти поля — обязательные поля схемы из контракта.
func hasKeys(t *testing.T, what string, v any, keys ...string) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("%s: не объект: %v", what, v)
	}
	var got []string
	for k := range m {
		got = append(got, k)
	}
	slices.Sort(got)
	slices.Sort(keys)
	if !slices.Equal(got, keys) {
		t.Fatalf("%s: поля %v, по контракту %v", what, got, keys)
	}
	return m
}

func items(t *testing.T, v map[string]any, key string) []any {
	t.Helper()
	list, ok := v[key].([]any)
	if !ok {
		t.Fatalf("%s — не массив: %v", key, v[key])
	}
	return list
}

func TestStudyRoutesFollowContract(t *testing.T) {
	store := studyContent()
	srv, c, _ := newStudyServer(t, store)

	// предметы: всегда четыре, точность null, пока ответов мало
	subjects := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects", "", http.StatusOK), "items")
	if len(subjects) != 4 {
		t.Fatalf("предметов %d", len(subjects))
	}
	alg := hasKeys(t, "Subject", subjects[2], "id", "title", "topics_total", "topics_done", "accuracy")
	if alg["id"] != "algorithms" || alg["title"] != "Алгоритмы и структуры данных" || alg["topics_total"] != 1.0 || alg["accuracy"] != nil {
		t.Fatalf("алгоритмы: %v", alg)
	}

	topicKeys := []string{"id", "subject", "title", "position", "status", "sections_total", "sections_done", "accuracy"}
	topics := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects/algorithms/topics", "", http.StatusOK), "items")
	if len(topics) != 1 {
		t.Fatalf("тем %d", len(topics))
	}
	tp := hasKeys(t, "Topic", topics[0], topicKeys...)
	if tp["id"] != "topic-sorting" || tp["status"] != "not_started" || tp["sections_total"] != 2.0 {
		t.Fatalf("тема: %v", tp)
	}
	if empty := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects/tgo/topics", "", http.StatusOK), "items"); len(empty) != 0 {
		t.Fatalf("у ТГО тем нет: %v", empty)
	}

	// урок: соседи, оглавление
	sec := hasKeys(t, "Section", getJSON(t, c, http.MethodGet, srv.URL+"/api/sections/section-bubble", "", http.StatusOK),
		"id", "topic_id", "subject", "title", "position", "body_md", "studied", "prev_section_id", "next_section_id", "toc")
	if sec["prev_section_id"] != nil || sec["next_section_id"] != "section-quicksort" || sec["studied"] != false {
		t.Fatalf("урок: %v", sec)
	}
	toc := items(t, sec, "toc")
	if len(toc) != 2 {
		t.Fatalf("оглавление: %v", toc)
	}
	hasKeys(t, "toc", toc[0], "id", "title", "studied")

	// «Изучено»: XP только за первую отметку
	for i, step := range []struct {
		body string
		xp   float64
	}{{`{"studied":true}`, 10}, {`{"studied":true}`, 0}, {`{"studied":false}`, 0}, {`{"studied":true}`, 0}} {
		v := hasKeys(t, "studied", getJSON(t, c, http.MethodPut, srv.URL+"/api/sections/section-bubble/studied", step.body, http.StatusOK),
			"studied", "xp_awarded")
		if v["xp_awarded"] != step.xp || v["studied"] != strings.Contains(step.body, "true") {
			t.Fatalf("шаг %d: %v", i, v)
		}
	}

	// тема: разделы и «Продолжить»
	td := hasKeys(t, "TopicDetail", getJSON(t, c, http.MethodGet, srv.URL+"/api/topics/topic-sorting", "", http.StatusOK),
		append(slices.Clone(topicKeys), "sections", "continue_section_id")...)
	if td["continue_section_id"] != "section-quicksort" || td["status"] != "in_progress" || td["sections_done"] != 1.0 {
		t.Fatalf("тема: %v", td)
	}
	secs := items(t, td, "sections")
	if first := hasKeys(t, "sections[0]", secs[0], "id", "title", "position", "studied"); first["studied"] != true {
		t.Fatalf("раздел: %v", first)
	}
	getJSON(t, c, http.MethodPut, srv.URL+"/api/sections/section-quicksort/studied", `{"studied":true}`, http.StatusOK)
	td = getJSON(t, c, http.MethodGet, srv.URL+"/api/topics/topic-sorting", "", http.StatusOK)
	if td["continue_section_id"] != nil || td["status"] != "done" {
		t.Fatalf("всё изучено — continue_section_id null: %v", td)
	}
	last := getJSON(t, c, http.MethodGet, srv.URL+"/api/sections/section-quicksort", "", http.StatusOK)
	if last["next_section_id"] != nil || last["prev_section_id"] != "section-bubble" || last["studied"] != true {
		t.Fatalf("последний урок: %v", last)
	}

	subjects = items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects", "", http.StatusOK), "items")
	if subjects[2].(map[string]any)["topics_done"] != 1.0 {
		t.Fatalf("тема изучена: %v", subjects[2])
	}

	// поиск
	res := hasKeys(t, "search", getJSON(t, c, http.MethodGet, srv.URL+"/api/search?q=%D1%81%D0%BE%D1%80%D1%82%D0%B8%D1%80%D0%BE%D0%B2%D0%BA%D0%B0&limit=1", "", http.StatusOK),
		"query", "results")
	if res["query"] != "сортировка" {
		t.Fatalf("query: %v", res["query"])
	}
	results := items(t, res, "results")
	if len(results) != 1 {
		t.Fatalf("limit=1: %v", results)
	}
	hasKeys(t, "SearchResult", results[0], "section_id", "title", "topic_id", "topic_title", "subject", "snippet")
	none := getJSON(t, c, http.MethodGet, srv.URL+"/api/search?q=zzzz", "", http.StatusOK)
	if r := items(t, none, "results"); len(r) != 0 {
		t.Fatalf("ничего не найдено — пустой массив: %v", r)
	}
}

func TestStudyAccuracyAndGap(t *testing.T) {
	store := studyContent()
	srv, c, _ := newStudyServer(t, store)
	getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects", "", http.StatusOK)
	sid := store.LastSession // ответы пишет B-06; здесь — прямо в хранилище, для сессии клиента

	store.AddAnswers(sid, "topic-sorting", 4, 1)
	tp := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects/algorithms/topics", "", http.StatusOK), "items")[0].(map[string]any)
	if tp["accuracy"] != nil || tp["status"] != "in_progress" {
		t.Fatalf("четыре ответа — точности ещё нет: %v", tp)
	}
	store.AddAnswers(sid, "topic-sorting", 6, 3) // 4 из 10
	tp = items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects/algorithms/topics", "", http.StatusOK), "items")[0].(map[string]any)
	if tp["accuracy"] != 0.4 || tp["status"] != "gap" {
		t.Fatalf("дыра: %v", tp)
	}
	alg := items(t, getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects", "", http.StatusOK), "items")[2].(map[string]any)
	if alg["accuracy"] != 0.4 {
		t.Fatalf("точность предмета: %v", alg)
	}
}

func TestStudyNotFound(t *testing.T) {
	srv, c, _ := newStudyServer(t, studyContent())
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/subjects/physics/topics", ""},
		{http.MethodGet, "/api/topics/topic-none", ""},
		{http.MethodGet, "/api/sections/section-none", ""},
		{http.MethodPut, "/api/sections/section-none/studied", `{"studied":true}`},
		{http.MethodGet, "/api/subjects/algorithms", ""},
	} {
		if v := getJSON(t, c, r.method, srv.URL+r.path, r.body, http.StatusNotFound); v["code"] != "not_found" {
			t.Fatalf("%s %s: %v", r.method, r.path, v)
		}
	}
}

func TestStudyRequiresSession(t *testing.T) {
	srv, _, _ := newStudyServer(t, studyContent())
	anon := browser(t)
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/subjects", ""},
		{http.MethodGet, "/api/subjects/algorithms/topics", ""},
		{http.MethodGet, "/api/topics/topic-sorting", ""},
		{http.MethodGet, "/api/sections/section-bubble", ""},
		{http.MethodPut, "/api/sections/section-bubble/studied", `{"studied":true}`},
		{http.MethodGet, "/api/search?q=sql", ""},
	} {
		if v := getJSON(t, anon, r.method, srv.URL+r.path, r.body, http.StatusUnauthorized); v["code"] != "no_session" {
			t.Fatalf("%s %s: %v", r.method, r.path, v)
		}
	}
}

func TestStudyBadRequests(t *testing.T) {
	srv, c, _ := newStudyServer(t, studyContent())
	put := srv.URL + "/api/sections/section-bubble/studied"
	for _, body := range []string{`{}`, `{"studied":"yes"}`, `{"studied":null}`, `not json`, `[true]`} {
		if v := getJSON(t, c, http.MethodPut, put, body, http.StatusBadRequest); v["code"] != "bad_request" {
			t.Fatalf("%s: %v", body, v)
		}
	}
	big := `{"studied":true,"x":"` + strings.Repeat("a", maxStudiedBody) + `"}`
	if v := getJSON(t, c, http.MethodPut, put, big, http.StatusRequestEntityTooLarge); v["code"] != "payload_too_large" {
		t.Fatalf("%v", v)
	}
	resp, b := call(t, c, http.MethodPut, put, `{"studied":true}`, map[string]string{"Content-Type": "text/plain"})
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain: %d %s", resp.StatusCode, b)
	}

	long := strings.Repeat("я", searchMaxQuery+1)
	for _, q := range []string{"", "q=", "q=a", "q=%20%20a%20%20", "q=" + long, "q=sql&limit=0", "q=sql&limit=21", "q=sql&limit=x"} {
		if v := getJSON(t, c, http.MethodGet, srv.URL+"/api/search?"+q, "", http.StatusBadRequest); v["code"] != "bad_request" {
			t.Fatalf("%q: %v", q, v)
		}
	}
	// ровно на границах — можно
	getJSON(t, c, http.MethodGet, srv.URL+"/api/search?q=ab&limit=20", "", http.StatusOK)
	getJSON(t, c, http.MethodGet, srv.URL+"/api/search?q="+strings.Repeat("я", searchMaxQuery), "", http.StatusOK)
}

func TestStudyMethods(t *testing.T) {
	srv, c, _ := newStudyServer(t, studyContent())
	for _, r := range []struct{ method, path, allow string }{
		{http.MethodPost, "/api/subjects", "GET, HEAD"},
		{http.MethodDelete, "/api/topics/topic-sorting", "GET, HEAD"},
		{http.MethodPost, "/api/sections/section-bubble/studied", "PUT"},
		{http.MethodGet, "/api/sections/section-bubble/studied", "PUT"},
		{http.MethodPut, "/api/search", "GET, HEAD"},
	} {
		resp, b := call(t, c, r.method, srv.URL+r.path, "", nil)
		if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != r.allow {
			t.Fatalf("%s %s: %d, Allow %q: %s", r.method, r.path, resp.StatusCode, resp.Header.Get("Allow"), b)
		}
	}
}

func TestStudyStoreFailureIs500(t *testing.T) {
	store := studyContent()
	srv, c, logs := newStudyServer(t, store)
	store.Err = errors.New("база недоступна")
	if v := getJSON(t, c, http.MethodGet, srv.URL+"/api/subjects", "", http.StatusInternalServerError); v["code"] != "internal" {
		t.Fatalf("%v", v)
	}
	if v := getJSON(t, c, http.MethodGet, srv.URL+"/api/search?q=sql", "", http.StatusInternalServerError); v["code"] != "internal" {
		t.Fatalf("%v", v)
	}
	if !strings.Contains(logs.String(), "база недоступна") {
		t.Fatal("ошибка хранилища не попала в журнал")
	}
}

func TestStudyRoutesNeedStudyService(t *testing.T) {
	srv := httptest.NewServer(NewRouter(testLogger(&bytes.Buffer{}), Deps{Sessions: session.New(memstore.New())}))
	t.Cleanup(srv.Close)
	if v := getJSON(t, browser(t), http.MethodGet, srv.URL+"/api/subjects", "", http.StatusNotFound); v["code"] != "not_found" {
		t.Fatalf("%v", v)
	}
}

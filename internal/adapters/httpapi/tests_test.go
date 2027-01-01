package httpapi

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/memstore"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
)

// testsContent: тема из двух вопросов — с кодом и общим материалом, и аудирование.
func testsContent() *quiztest.Store {
	opts := []quiz.Option{{ID: "a", TextMD: "O(n log n)"}, {ID: "b", TextMD: "O(n²)"}}
	return quiztest.New(quiztest.Topic{ID: "topic-sorting", Title: "Сортировки", Questions: []quiztest.Question{
		{Question: quiz.Question{ID: "q-1", Subject: "algorithms", TopicID: "topic-sorting", Kind: "single", TextMD: "Сложность?",
			CodeLang: "python", CodeSource: "sorted(xs)", SharedID: "m-1", SharedBodyMD: "Таблица", Options: opts},
			Correct: []string{"a"}, ExplanationMD: "Timsort.", SectionID: "section-quick"},
		{Question: quiz.Question{ID: "q-2", Subject: "algorithms", TopicID: "topic-sorting", Kind: "multiple", TextMD: "Какие?",
			ListenText: "Listen.", ListenLang: "en-GB", Options: opts},
			Correct: []string{"a", "b"}, ExplanationMD: "Обе."},
	}})
}

func newTestsServer(t *testing.T, store quiz.Store) (*httptest.Server, *http.Client, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	srv := httptest.NewServer(NewRouter(testLogger(&logs), Deps{
		Sessions: session.New(memstore.New()),
		Quiz:     quiz.New(store),
	}))
	t.Cleanup(srv.Close)
	c := browser(t)
	if resp, _ := call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("сессия: %d", resp.StatusCode)
	}
	return srv, c, &logs
}

func TestTestsRoutesFollowContract(t *testing.T) {
	srv, c, _ := newTestsServer(t, testsContent())
	start := `{"mode":"topic","topic_id":"topic-sorting"}`

	// TestAttempt: обязательные поля; Question — без верных ответов
	a := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", start, http.StatusCreated)
	hasKeys(t, "TestAttempt", a, "id", "mode", "title", "status", "started_at", "questions", "answers", "resumed")
	if a["mode"] != "topic" || a["status"] != "active" || a["title"] != "Тест по теме «Сортировки»" {
		t.Fatalf("тест: %v", a)
	}
	id := a["id"].(string)
	qs := items(t, a, "questions")
	if len(qs) != 2 {
		t.Fatalf("вопросов: %d", len(qs))
	}
	byID := map[string]map[string]any{}
	for _, q := range qs {
		m := hasKeys(t, "Question", q, "id", "subject", "topic_id", "kind", "text_md", "code", "shared_material", "listen", "options")
		byID[m["id"].(string)] = m
		for _, o := range items(t, m, "options") {
			hasKeys(t, "Option", o, "id", "text_md")
		}
	}
	q1, q2 := byID["q-1"], byID["q-2"]
	hasKeys(t, "CodeSnippet", q1["code"], "lang", "source")
	hasKeys(t, "SharedMaterial", q1["shared_material"], "id", "body_md")
	if q1["listen"] != nil || q2["code"] != nil || q2["shared_material"] != nil {
		t.Fatalf("пустые блоки — null: %v / %v", q1, q2)
	}
	if l := hasKeys(t, "listen", q2["listen"], "text", "lang"); l["text"] != "Listen." {
		t.Fatalf("аудирование: %v", l)
	}

	// повторный «Начать» — тот же тест, 200
	if again := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", start, http.StatusOK); again["id"] != id {
		t.Fatalf("незавершённый тест не продолжился: %v", again["id"])
	}

	for q, body := range map[string]string{"q-1": `{"selected":["a"]}`, "q-2": `{"selected":["a"]}`} {
		resp, b := call(t, c, http.MethodPut, srv.URL+"/api/tests/"+id+"/answers/"+q, body, nil)
		if resp.StatusCode != http.StatusNoContent || len(b) != 0 {
			t.Fatalf("ответ %s: %d %s", q, resp.StatusCode, b)
		}
	}
	got := getJSON(t, c, http.MethodGet, srv.URL+"/api/tests/"+id, "", http.StatusOK)
	hasKeys(t, "TestAttempt", got, "id", "mode", "title", "status", "started_at", "questions", "answers") // resumed — только у POST
	answers := got["answers"].(map[string]any)
	if len(answers) != 2 || answers["q-1"].([]any)[0] != "a" {
		t.Fatalf("ответы после перезагрузки: %v", answers)
	}

	if v := getJSON(t, c, http.MethodGet, srv.URL+"/api/tests/"+id+"/review", "", http.StatusConflict); v["code"] != "attempt_not_finished" {
		t.Fatalf("разбор до завершения: %v", v)
	}

	res := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests/"+id+"/finish", "", http.StatusOK)
	hasKeys(t, "TestResult", res, "attempt_id", "correct", "total", "accuracy", "time_seconds", "xp_awarded",
		"leveled_up", "level", "xp_to_next", "achievements", "mistakes_added")
	if res["correct"] != 1.0 || res["total"] != 2.0 || res["accuracy"] != 0.5 || res["mistakes_added"] != 1.0 || res["attempt_id"] != id ||
		res["xp_awarded"] != 10.0 || res["level"] != 1.0 || res["xp_to_next"] != 40.0 || res["leveled_up"] != false { // верный ответ и все отвечены
		t.Fatalf("итог: %v", res)
	}
	if again := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests/"+id+"/finish", "", http.StatusOK); again["correct"] != 1.0 {
		t.Fatalf("повторное завершение: %v", again)
	}
	if v := getJSON(t, c, http.MethodPut, srv.URL+"/api/tests/"+id+"/answers/q-1", `{"selected":[]}`, http.StatusConflict); v["code"] != "attempt_finished" {
		t.Fatalf("ответ после завершения: %v", v)
	}

	rev := getJSON(t, c, http.MethodGet, srv.URL+"/api/tests/"+id+"/review", "", http.StatusOK)
	hasKeys(t, "review", rev, "attempt_id", "items")
	list := items(t, rev, "items")
	if len(list) != 2 {
		t.Fatalf("разбор: %v", list)
	}
	for _, it := range list {
		m := hasKeys(t, "ReviewItem", it, "number", "question", "selected", "correct", "is_correct", "explanation_md", "section_id", "listen_text")
		switch m["question"].(map[string]any)["id"] {
		case "q-1":
			if m["is_correct"] != true || m["section_id"] != "section-quick" || m["listen_text"] != nil {
				t.Fatalf("q-1: %v", m)
			}
		case "q-2":
			if m["is_correct"] != false || m["section_id"] != nil || m["listen_text"] != "Listen." || len(m["correct"].([]any)) != 2 {
				t.Fatalf("q-2: %v", m)
			}
		}
	}
	only := getJSON(t, c, http.MethodGet, srv.URL+"/api/tests/"+id+"/review?only_mistakes=true", "", http.StatusOK)
	if l := items(t, only, "items"); len(l) != 1 {
		t.Fatalf("только ошибки: %v", l)
	}
}

func TestTestsPracticeModes(t *testing.T) {
	srv, c, _ := newTestsServer(t, testsContent())
	if v := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"mistakes"}`, http.StatusConflict); v["message"] != "Ошибок нет" {
		t.Fatalf("пустые ошибки: %v", v)
	}
	mixed := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"mixed","subjects":["algorithms"],"count":1,"weak_bias":true}`, http.StatusCreated)
	qs := items(t, mixed, "questions")
	if mixed["mode"] != "mixed" || mixed["title"] != "Смешанный тест" || len(qs) != 1 {
		t.Fatalf("смешанный: %v", mixed)
	}
	id, q := mixed["id"].(string), qs[0].(map[string]any)["id"].(string)
	call(t, c, http.MethodPut, srv.URL+"/api/tests/"+id+"/answers/"+q, `{"selected":["b"]}`, nil)
	getJSON(t, c, http.MethodPost, srv.URL+"/api/tests/"+id+"/finish", "", http.StatusOK)

	m := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"mistakes"}`, http.StatusCreated)
	if got := items(t, m, "questions"); m["mode"] != "mistakes" || len(got) != 1 || got[0].(map[string]any)["id"] != q {
		t.Fatalf("работа над ошибками: %v", m)
	}
}

// Незавершённый тест режима возвращается вместо нового: 200 и resumed = true, настройки запроса не применяются.
// Новый — 201 и resumed = false.
func TestTestsResumed(t *testing.T) {
	store := testsContent()
	store.Topics = append(store.Topics, quiztest.Topic{ID: "topic-sql", Title: "SQL", Questions: []quiztest.Question{
		{Question: quiz.Question{ID: "q-sql", Subject: "databases", TopicID: "topic-sql", Kind: "single", TextMD: "?",
			Options: []quiz.Option{{ID: "a", TextMD: "1"}, {ID: "b", TextMD: "2"}}}, Correct: []string{"a"}},
	}})
	srv, c, _ := newTestsServer(t, store)
	post := func(body string, status int, resumed bool) (id string, subjects map[string]bool) {
		t.Helper()
		a := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", body, status)
		if a["resumed"] != resumed {
			t.Fatalf("%s: resumed = %v, ожидалось %v", body, a["resumed"], resumed)
		}
		subjects = map[string]bool{}
		for _, q := range items(t, a, "questions") {
			subjects[q.(map[string]any)["subject"].(string)] = true
		}
		return a["id"].(string), subjects
	}
	finish := func(id string) {
		t.Helper()
		getJSON(t, c, http.MethodPost, srv.URL+"/api/tests/"+id+"/finish", "", http.StatusOK)
	}

	// mixed: просили только базы данных, но открыт тест по алгоритмам — он и вернулся
	onlyDB := `{"mode":"mixed","subjects":["databases"],"count":1}`
	first, _ := post(`{"mode":"mixed","subjects":["algorithms"]}`, http.StatusCreated, false)
	again, subjects := post(onlyDB, http.StatusOK, true)
	if again != first || !subjects["algorithms"] || subjects["databases"] {
		t.Fatalf("вернулся %s (открыт %s), предметы %v", again, first, subjects)
	}
	call(t, c, http.MethodPut, srv.URL+"/api/tests/"+first+"/answers/q-1", `{"selected":["b"]}`, nil) // будет ошибка
	finish(first)
	// тест завершён — новый запрос начинает тест со своими настройками
	if id, subjects := post(onlyDB, http.StatusCreated, false); id == first || !subjects["databases"] || subjects["algorithms"] {
		t.Fatalf("новый тест %s, предметы %v", id, subjects)
	}

	mistakes, _ := post(`{"mode":"mistakes"}`, http.StatusCreated, false)
	if id, _ := post(`{"mode":"mistakes","count":1}`, http.StatusOK, true); id != mistakes {
		t.Fatalf("работа над ошибками: %s вместо %s", id, mistakes)
	}
}

func TestTestsErrors(t *testing.T) {
	store := testsContent()
	store.Topics = append(store.Topics, quiztest.Topic{ID: "topic-empty", Title: "Пусто"})
	srv, c, _ := newTestsServer(t, store)
	a := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"topic","topic_id":"topic-sorting"}`, http.StatusCreated)
	id := a["id"].(string)

	for _, r := range []struct {
		method, path, body string
		status             int
		code               string
	}{
		{http.MethodPost, "/api/tests", `{"mode":"topic","topic_id":"nope"}`, 404, "not_found"},
		{http.MethodPost, "/api/tests", `{"mode":"topic","topic_id":"topic-empty"}`, 409, "no_questions"},
		{http.MethodPost, "/api/tests", `{"mode":"topic"}`, 400, "bad_request"},
		{http.MethodPost, "/api/tests", `{"mode":"exam"}`, 400, "bad_request"},
		{http.MethodPost, "/api/tests", `{"mode":"mistakes"}`, 409, "no_questions"},
		{http.MethodPost, "/api/tests", `{"mode":"mixed","subjects":["tgo"]}`, 409, "no_questions"},
		{http.MethodPost, "/api/tests", `{"mode":"mixed","subjects":["physics"]}`, 400, "bad_request"},
		{http.MethodPost, "/api/tests", `{"mode":"mixed","count":51}`, 400, "bad_request"},
		{http.MethodPost, "/api/tests", `{"mode":"mixed","count":0}`, 400, "bad_request"},
		{http.MethodPost, "/api/tests", `not json`, 400, "bad_request"},
		{http.MethodGet, "/api/tests/test-999", "", 404, "not_found"},
		{http.MethodPost, "/api/tests/test-999/finish", "", 404, "not_found"},
		{http.MethodGet, "/api/tests/test-999/review", "", 404, "not_found"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-9", `{"selected":["a"]}`, 404, "not_found"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-1", `{"selected":["a","b"]}`, 400, "bad_request"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-1", `{"selected":["z"]}`, 400, "bad_request"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-1", `{}`, 400, "bad_request"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-1", `{"selected":"a"}`, 400, "bad_request"},
		{http.MethodGet, "/api/tests/" + id + "/review?only_mistakes=yes", "", 400, "bad_request"},
		{http.MethodPut, "/api/tests/" + id + "/answers/q-1", `{"selected":["` + strings.Repeat("a", maxAnswerBody) + `"]}`, 413, "payload_too_large"},
	} {
		if v := getJSON(t, c, r.method, srv.URL+r.path, r.body, r.status); v["code"] != r.code {
			t.Errorf("%s %s %s: %v", r.method, r.path, r.body, v)
		}
	}

	// чужой тест неотличим от несуществующего
	other := browser(t)
	call(t, other, http.MethodGet, srv.URL+"/api/me", "", nil)
	if v := getJSON(t, other, http.MethodGet, srv.URL+"/api/tests/"+id, "", http.StatusNotFound); v["code"] != "not_found" {
		t.Fatalf("чужой тест: %v", v)
	}

	resp, b := call(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"topic"}`, map[string]string{"Content-Type": "text/plain"})
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain: %d %s", resp.StatusCode, b)
	}
}

func TestTestsRequireSession(t *testing.T) {
	srv, _, _ := newTestsServer(t, testsContent())
	anon := browser(t)
	for _, r := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/tests", `{"mode":"topic","topic_id":"topic-sorting"}`},
		{http.MethodGet, "/api/tests/test-1", ""},
		{http.MethodPut, "/api/tests/test-1/answers/q-1", `{"selected":["a"]}`},
		{http.MethodPost, "/api/tests/test-1/finish", ""},
		{http.MethodGet, "/api/tests/test-1/review", ""},
	} {
		if v := getJSON(t, anon, r.method, srv.URL+r.path, r.body, http.StatusUnauthorized); v["code"] != "no_session" {
			t.Fatalf("%s %s: %v", r.method, r.path, v)
		}
	}
}

func TestTestsMethods(t *testing.T) {
	srv, c, _ := newTestsServer(t, testsContent())
	for _, r := range []struct{ method, path, allow string }{
		{http.MethodGet, "/api/tests", "POST"},
		{http.MethodPost, "/api/tests/test-1", "GET, HEAD"},
		{http.MethodPost, "/api/tests/test-1/answers/q-1", "PUT"},
		{http.MethodGet, "/api/tests/test-1/finish", "POST"},
		{http.MethodPost, "/api/tests/test-1/review", "GET, HEAD"},
	} {
		resp, b := call(t, c, r.method, srv.URL+r.path, "", nil)
		if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != r.allow {
			t.Fatalf("%s %s: %d, Allow %q: %s", r.method, r.path, resp.StatusCode, resp.Header.Get("Allow"), b)
		}
	}
}

func TestTestsStoreFailureIs500(t *testing.T) {
	store := testsContent()
	srv, c, logs := newTestsServer(t, store)
	store.Err = errors.New("база недоступна")
	if v := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"topic","topic_id":"topic-sorting"}`, http.StatusInternalServerError); v["code"] != "internal" {
		t.Fatalf("%v", v)
	}
	if !strings.Contains(logs.String(), "база недоступна") {
		t.Fatal("ошибка хранилища не попала в журнал")
	}
}

func TestTestsRoutesNeedQuizService(t *testing.T) {
	srv := httptest.NewServer(NewRouter(testLogger(&bytes.Buffer{}), Deps{Sessions: session.New(memstore.New())}))
	t.Cleanup(srv.Close)
	c := browser(t)
	call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil)
	if v := getJSON(t, c, http.MethodPost, srv.URL+"/api/tests", `{"mode":"topic"}`, http.StatusNotFound); v["code"] != "not_found" {
		t.Fatalf("%v", v)
	}
}

// Сообщение есть для любого режима: пустой текст пользователь увидел бы как пустую ошибку.
func TestNoQuestionsMessage(t *testing.T) {
	for mode, want := range map[string]string{
		quiz.ModeTopic: "В теме пока нет вопросов", quiz.ModeMistakes: "Ошибок нет",
		quiz.ModeMixed: "В выбранных предметах пока нет вопросов", "exam": "Нет подходящих вопросов",
	} {
		if got := noQuestionsMessage(mode); got != want {
			t.Errorf("%s: %q, ожидалось %q", mode, got, want)
		}
	}
}

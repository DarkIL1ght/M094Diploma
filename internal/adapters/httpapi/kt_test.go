package httpapi

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	examfile "github.com/DarkIL1ght/M094Diploma/content"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/memstore"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt/kttest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
)

func ktContent() *kttest.Store {
	var qs []quiztest.Question
	for subject, n := range map[string]int{"english": 50, "tgo": 30, "algorithms": 30, "databases": 20} {
		for i := range n {
			q := quiz.Question{ID: fmt.Sprintf("%s-%d", subject, i), Subject: subject, TopicID: subject, Kind: "single", TextMD: "?",
				Options: []quiz.Option{{ID: "a", TextMD: "1"}, {ID: "b", TextMD: "2"}}}
			if subject == "english" {
				q.ListenText, q.ListenLang = "She went.", "en-GB"
			}
			qs = append(qs, quiztest.Question{Question: q, Correct: []string{"a"}, ExplanationMD: "Потому что.", SectionID: "sec"})
		}
	}
	return kttest.New(qs...)
}

func newKTServer(t *testing.T, store kt.Store) (*httptest.Server, *http.Client, *bytes.Buffer) {
	t.Helper()
	cfg, err := kt.ParseConfig(examfile.ExamConfig)
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	srv := httptest.NewServer(NewRouter(testLogger(&logs), Deps{Sessions: session.New(memstore.New()), KT: kt.New(store, cfg)}))
	t.Cleanup(srv.Close)
	c := browser(t)
	call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil)
	return srv, c, &logs
}

func TestKTRoutesFollowContract(t *testing.T) {
	srv, c, _ := newKTServer(t, ktContent())
	api := srv.URL + "/api/kt"

	cfg := getJSON(t, c, http.MethodGet, api+"/config", "", http.StatusOK)
	for _, k := range []string{"updated", "group", "blocks", "scoring_rules", "tracks", "rules"} {
		if cfg[k] == nil {
			t.Fatalf("KtConfig без %s: %v", k, cfg)
		}
	}
	if l := items(t, getJSON(t, c, http.MethodGet, api+"/attempts", "", http.StatusOK), "items"); len(l) != 0 {
		t.Fatalf("история нового пользователя: %v", l)
	}

	a := getJSON(t, c, http.MethodPost, api+"/attempts", `{"track":"research"}`, http.StatusCreated)
	hasKeys(t, "KtAttempt", a, "id", "track", "status", "started_at", "deadline_at", "server_time", "remaining_seconds", "partial", "tasks")
	grid := items(t, a, "tasks")
	if a["track"] != "research" || a["status"] != "active" || a["remaining_seconds"] != 14100.0 || a["partial"] != false || len(grid) != 130 {
		t.Fatalf("попытка: %v, %d заданий", a["status"], len(grid))
	}
	id := a["id"].(string)
	first := hasKeys(t, "KtTaskSummary", grid[0], "id", "block", "position", "answered", "flagged")
	dup := getJSON(t, c, http.MethodPost, api+"/attempts", `{"track":"profile"}`, http.StatusConflict)
	if dup["code"] != "attempt_active" || dup["details"].(map[string]any)["attempt_id"] != id {
		t.Fatalf("вторая попытка: %v", dup)
	}

	task := api + "/attempts/" + id + "/tasks/" + first["id"].(string)
	q := getJSON(t, c, http.MethodGet, task, "", http.StatusOK)
	hasKeys(t, "KtTask", q, "id", "subject", "topic_id", "kind", "text_md", "code", "shared_material", "options",
		"block", "position", "selected", "flagged", "calculator_allowed", "listen")
	listen := hasKeys(t, "listen", q["listen"], "text", "lang", "plays_left", "max_plays")
	if q["id"] != first["id"] || q["block"] != "english" || q["position"] != 1.0 || q["calculator_allowed"] != false || len(items(t, q, "selected")) != 0 ||
		listen["plays_left"] != 2.0 || listen["max_plays"] != 2.0 {
		t.Fatalf("задание: %v", q)
	}
	db := getJSON(t, c, http.MethodGet, api+"/attempts/"+id+"/tasks/"+grid[129].(map[string]any)["id"].(string), "", http.StatusOK)
	if db["listen"] != nil || db["calculator_allowed"] != true {
		t.Fatalf("задание по базам данных: %v", db)
	}

	saved := getJSON(t, c, http.MethodPut, task+"/answer", `{"selected":["a"],"flagged":true}`, http.StatusOK)
	hasKeys(t, "answer", saved, "task", "remaining_seconds")
	if s := hasKeys(t, "KtTaskSummary", saved["task"], "id", "block", "position", "answered", "flagged"); s["answered"] != true || s["flagged"] != true || saved["remaining_seconds"].(float64) < 14000 {
		t.Fatalf("сохранение: %v", saved)
	}
	for _, want := range []float64{1, 0} {
		if v := getJSON(t, c, http.MethodPost, task+"/listen", "", http.StatusOK); v["plays_left"] != want {
			t.Fatalf("прослушивание: %v", v)
		}
	}
	if v := getJSON(t, c, http.MethodPost, task+"/listen", "", http.StatusConflict); v["code"] != "listen_limit" {
		t.Fatalf("лимит: %v", v)
	}
	for _, path := range []string{"/result", "/review"} {
		if v := getJSON(t, c, http.MethodGet, api+"/attempts/"+id+path, "", http.StatusConflict); v["code"] != "attempt_not_finished" {
			t.Fatalf("%s до завершения: %v", path, v)
		}
	}
	live := items(t, getJSON(t, c, http.MethodGet, api+"/attempts", "", http.StatusOK), "items")[0]
	m := hasKeys(t, "KtAttemptListItem", live, "id", "track", "status", "active", "started_at", "total", "max_points", "passed", "remaining_seconds", "answered_count", "tasks_count", "partial")
	if m["active"] != true || m["total"] != nil || m["passed"] != nil || m["remaining_seconds"] == nil || m["answered_count"] != 1.0 || m["tasks_count"] != 130.0 || m["max_points"] != 150.0 || m["partial"] != false {
		t.Fatalf("идущая в истории: %v", m)
	}

	res := getJSON(t, c, http.MethodPost, api+"/attempts/"+id+"/finish", "", http.StatusOK)
	hasKeys(t, "KtResult", res, "attempt_id", "track", "total", "max_points", "pass_points", "passed", "partial", "blocks", "previous_total",
		"time_spent_seconds", "xp_awarded", "achievements")
	blocks := items(t, res, "blocks")
	b := hasKeys(t, "block", blocks[0], "block", "title", "score", "max", "threshold", "passed", "partial")
	if res["attempt_id"] != id || res["total"] != 1.0 || res["pass_points"] != 75.0 || res["passed"] != false || res["partial"] != false || res["previous_total"] != nil || res["xp_awarded"] != 2.0 || len(blocks) != 4 ||
		b["block"] != "english" || b["score"] != 1.0 || b["max"] != 50.0 || b["threshold"] != 25.0 || b["partial"] != false {
		t.Fatalf("итог: %v", res)
	}
	if again := getJSON(t, c, http.MethodGet, api+"/attempts/"+id+"/result", "", http.StatusOK); again["total"] != 1.0 {
		t.Fatalf("итог ещё раз: %v", again)
	}
	if v := getJSON(t, c, http.MethodPut, task+"/answer", `{"flagged":false}`, http.StatusConflict); v["code"] != "attempt_finished" {
		t.Fatalf("ответ после завершения: %v", v)
	}
	done := items(t, getJSON(t, c, http.MethodGet, api+"/attempts", "", http.StatusOK), "items")[0].(map[string]any)
	if done["active"] != false || done["total"] != 1.0 || done["passed"] != false || done["remaining_seconds"] != nil {
		t.Fatalf("завершённая в истории: %v", done)
	}

	rev := getJSON(t, c, http.MethodGet, api+"/attempts/"+id+"/review?block=english", "", http.StatusOK)
	hasKeys(t, "review", rev, "attempt_id", "items")
	list := items(t, rev, "items")
	it := hasKeys(t, "ReviewItem", list[0], "number", "block", "question", "selected", "correct", "is_correct", "points", "explanation_md", "section_id", "listen_text")
	if len(list) != 50 || it["number"] != 1.0 || it["points"] != 1.0 || it["is_correct"] != true || it["listen_text"] != "She went." || it["section_id"] != "sec" {
		t.Fatalf("разбор: %d, %v", len(list), it)
	}
	if l := items(t, getJSON(t, c, http.MethodGet, api+"/attempts/"+id+"/review?only_mistakes=true", "", http.StatusOK), "items"); len(l) != 129 {
		t.Fatalf("только ошибки: %d", len(l))
	}
}

// Вопросов меньше нормы: partial есть у попытки, в истории, в итоге и у блока, максимум — по заданиям варианта,
// пороги пропорциональны: блок ⌈7×1/20⌉ = 1, проходной ⌈30×2/70⌉ = 1.
func TestKTPartial(t *testing.T) {
	q := quiz.Question{ID: "db-1", Subject: "databases", TopicID: "db", Kind: "single", TextMD: "?",
		Options: []quiz.Option{{ID: "a", TextMD: "1"}, {ID: "b", TextMD: "2"}}}
	srv, c, _ := newKTServer(t, kttest.New(quiztest.Question{Question: q, Correct: []string{"a"}}))
	api := srv.URL + "/api/kt/attempts"
	a := getJSON(t, c, http.MethodPost, api, `{"track":"profile"}`, http.StatusCreated)
	if a["partial"] != true {
		t.Fatalf("попытка: %v", a)
	}
	if it := items(t, getJSON(t, c, http.MethodGet, api, "", http.StatusOK), "items")[0].(map[string]any); it["partial"] != true || it["max_points"] != 2.0 {
		t.Fatalf("история: %v", it)
	}
	res := getJSON(t, c, http.MethodPost, api+"/"+a["id"].(string)+"/finish", "", http.StatusOK)
	b := items(t, res, "blocks")[1].(map[string]any)
	if res["partial"] != true || res["max_points"] != 2.0 || b["partial"] != true || b["max"] != 2.0 || b["threshold"] != 1.0 || res["pass_points"] != 1.0 {
		t.Fatalf("итог: %v", res)
	}
}

func TestKTErrors(t *testing.T) {
	store := ktContent()
	srv, c, logs := newKTServer(t, store)
	api := srv.URL + "/api/kt/attempts"
	a := getJSON(t, c, http.MethodPost, api, `{"track":"profile"}`, http.StatusCreated)
	id := a["id"].(string)
	task := "/" + id + "/tasks/" + items(t, a, "tasks")[0].(map[string]any)["id"].(string)
	for _, r := range []struct {
		method, path, body string
		status             int
		code               string
	}{
		{http.MethodPost, "", `{"track":"other"}`, 400, "bad_request"},
		{http.MethodPost, "", `{}`, 400, "bad_request"},
		{http.MethodPost, "", `not json`, 400, "bad_request"},
		{http.MethodGet, "/kt-999", "", 404, "not_found"},
		{http.MethodGet, "/" + id + "/tasks/nope", "", 404, "not_found"},
		{http.MethodPost, "/kt-999/finish", "", 404, "not_found"},
		{http.MethodPut, task + "/answer", `{}`, 400, "bad_request"},
		{http.MethodPut, task + "/answer", `{"selected":["z"]}`, 400, "bad_request"},
		{http.MethodPut, task + "/answer", `{"selected":"a"}`, 400, "bad_request"},
		{http.MethodPost, task + "/listen", "", 404, "not_found"}, // не аудирование
		{http.MethodGet, "/" + id + "/review?only_mistakes=yes", "", 400, "bad_request"},
		{http.MethodGet, "/" + id + "/review?block=physics", "", 400, "bad_request"},
	} {
		if v := getJSON(t, c, r.method, api+r.path, r.body, r.status); v["code"] != r.code {
			t.Errorf("%s %s %s: %v", r.method, r.path, r.body, v)
		}
	}

	store.Rewind(2 * time.Hour)
	if v := getJSON(t, c, http.MethodPut, api+task+"/answer", `{"selected":["a"]}`, http.StatusConflict); v["code"] != "attempt_expired" {
		t.Fatalf("время вышло: %v", v)
	}
	if v := getJSON(t, c, http.MethodGet, api+"/"+id, "", http.StatusOK); v["status"] != "expired" || v["remaining_seconds"] != 0.0 {
		t.Fatalf("истёкшая попытка: %v", v["status"])
	}

	empty, ec, _ := newKTServer(t, kttest.New())
	if v := getJSON(t, ec, http.MethodPost, empty.URL+"/api/kt/attempts", `{"track":"profile"}`, http.StatusConflict); v["code"] != "no_questions" {
		t.Fatalf("без вопросов: %v", v)
	}

	store.Err = errors.New("база недоступна")
	if v := getJSON(t, c, http.MethodGet, api, "", http.StatusInternalServerError); v["code"] != "internal" || !strings.Contains(logs.String(), "база недоступна") {
		t.Fatalf("ошибка хранилища: %v", v)
	}
}

func TestKTAccess(t *testing.T) {
	srv, c, _ := newKTServer(t, ktContent())
	anon := browser(t)
	for _, r := range []struct{ method, path, body, wrong, allow string }{
		{http.MethodGet, "/config", "", http.MethodPost, "GET, HEAD"},
		{http.MethodGet, "/attempts", "", http.MethodDelete, "GET, HEAD, POST"},
		{http.MethodPost, "/attempts", `{"track":"profile"}`, http.MethodDelete, "GET, HEAD, POST"},
		{http.MethodGet, "/attempts/kt-1", "", http.MethodPost, "GET, HEAD"},
		{http.MethodGet, "/attempts/kt-1/tasks/q", "", http.MethodPost, "GET, HEAD"},
		{http.MethodPut, "/attempts/kt-1/tasks/q/answer", `{"flagged":true}`, http.MethodGet, "PUT"},
		{http.MethodPost, "/attempts/kt-1/tasks/q/listen", "", http.MethodGet, "POST"},
		{http.MethodPost, "/attempts/kt-1/finish", "", http.MethodGet, "POST"},
		{http.MethodGet, "/attempts/kt-1/result", "", http.MethodPost, "GET, HEAD"},
		{http.MethodGet, "/attempts/kt-1/review", "", http.MethodPost, "GET, HEAD"},
	} {
		if v := getJSON(t, anon, r.method, srv.URL+"/api/kt"+r.path, r.body, http.StatusUnauthorized); v["code"] != "no_session" {
			t.Errorf("%s %s без сессии: %v", r.method, r.path, v)
		}
		if resp, _ := call(t, c, r.wrong, srv.URL+"/api/kt"+r.path, "", nil); resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != r.allow {
			t.Errorf("%s %s: %d, Allow %q", r.wrong, r.path, resp.StatusCode, resp.Header.Get("Allow"))
		}
	}
}

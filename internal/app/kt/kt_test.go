package kt_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt/kttest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

var ctx = context.Background()

// pool — вопросы предмета: topics тем по n вопросов, верный вариант — a. Вопросы темы l0 английского — на аудирование.
func pool(subject string, topics, n int) []quiztest.Question {
	var out []quiztest.Question
	for t := range topics {
		for i := range n {
			q := quiz.Question{ID: fmt.Sprintf("%s-%d-%d", subject, t, i), Subject: subject, TopicID: fmt.Sprintf("%s-%d", subject, t),
				Kind: "single", TextMD: "?", Options: []quiz.Option{{ID: "a", TextMD: "1"}, {ID: "b", TextMD: "2"}, {ID: "c", TextMD: "3"}}}
			if subject == "english" && t == 0 {
				q.ListenText, q.ListenLang = "Listen.", "en-GB"
			}
			out = append(out, quiztest.Question{Question: q, Correct: []string{"a"}, ExplanationMD: "Потому что."})
		}
	}
	return out
}

func newStore() *kttest.Store {
	return kttest.New(slices.Concat(pool("english", 13, 20), pool("tgo", 8, 20), pool("algorithms", 10, 20), pool("databases", 16, 20))...)
}

func newService(t *testing.T) (*kt.Service, *kttest.Store) {
	t.Helper()
	st := newStore()
	return kt.New(st, config(t)), st
}

func start(t *testing.T, svc *kt.Service, track string) kt.State {
	t.Helper()
	a, err := svc.Start(ctx, "me", track)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// answer отвечает верно на первые right[блок] заданий блока, а на следующие wrong[блок] — неверно.
func answer(t *testing.T, svc *kt.Service, a kt.State, right, wrong map[string]int) {
	t.Helper()
	seen := map[string]int{}
	for _, task := range a.Tasks {
		seen[task.Block]++
		option := "a"
		switch n := seen[task.Block]; {
		case n <= right[task.Block]:
		case n <= right[task.Block]+wrong[task.Block]:
			option = "b"
		default:
			continue
		}
		if _, _, err := svc.Answer(ctx, "me", a.ID, task.ID, kt.Answer{Selected: &[]string{option}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStartFollowsFormat(t *testing.T) {
	for track, want := range map[string]struct {
		minutes, max int
		blocks       []string
		tasks        map[string]int
	}{
		"research": {235, 150, []string{"english", "tgo", "algorithms", "databases"}, map[string]int{"english": 50, "tgo": 30, "algorithms": 30, "databases": 20}},
		"profile":  {100, 70, []string{"algorithms", "databases"}, map[string]int{"algorithms": 30, "databases": 20}},
	} {
		svc, _ := newService(t)
		a := start(t, svc, track)
		if a.Track != track || a.Status != kt.Active || a.MaxPoints != want.max || a.Partial || a.DeadlineAt.Sub(a.StartedAt) != time.Duration(want.minutes)*time.Minute {
			t.Errorf("%s: %+v", track, a.Attempt)
		}
		if a.Remaining > want.minutes*60 || a.Remaining < want.minutes*60-5 || a.ServerTime.Before(a.StartedAt) {
			t.Errorf("%s: осталось %d с", track, a.Remaining)
		}
		var blocks []string
		count, ids := map[string]int{}, map[string]bool{}
		for i, task := range a.Tasks {
			if task.Position != i+1 || task.Answered || task.Flagged || ids[task.ID] {
				t.Fatalf("%s: задание %+v", track, task)
			}
			if len(blocks) == 0 || blocks[len(blocks)-1] != task.Block {
				blocks = append(blocks, task.Block)
			}
			ids[task.ID] = true
			count[task.Block]++
		}
		if !slices.Equal(blocks, want.blocks) || fmt.Sprint(count) != fmt.Sprint(want.tasks) {
			t.Errorf("%s: блоки %v, заданий %v", track, blocks, count)
		}
	}
}

// Вариант охватывает все темы блока поровну; темы идут по порядку.
func TestVariantCoversTopics(t *testing.T) {
	svc, _ := newService(t)
	a := start(t, svc, "profile")
	perTopic := map[string]int{}
	var order []string
	for _, task := range a.Tasks {
		v, err := svc.Task(ctx, "me", a.ID, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		if perTopic[v.Question.TopicID] == 0 {
			order = append(order, v.Question.TopicID)
		}
		perTopic[v.Question.TopicID]++
	}
	if len(perTopic) != 26 { // 10 тем алгоритмов и 16 баз данных
		t.Fatalf("тем в варианте: %d", len(perTopic))
	}
	for id, n := range perTopic {
		if id[0] == 'a' && n != 3 || id[0] == 'd' && n != 1 && n != 2 {
			t.Errorf("тема %s: %d заданий", id, n)
		}
	}
	if order[0] != "algorithms-0" || order[9] != "algorithms-9" || order[25] != "databases-15" {
		t.Errorf("порядок тем: %v", order)
	}
}

// Задания к одному тексту берутся вместе, а не по одному из разных текстов, и идут подряд.
func TestVariantKeepsSharedMaterial(t *testing.T) {
	qs := pool("tgo", 5, 24)
	for i := range qs {
		qs[i].SharedID = fmt.Sprintf("m-%d", i/6) // в теме 4 текста по 6 вопросов
	}
	for range 10 {
		svc := kt.New(kttest.New(slices.Concat(qs, pool("english", 5, 20), pool("algorithms", 5, 20), pool("databases", 5, 20))...), config(t))
		a := start(t, svc, "research")
		materials := map[string]int{}
		prev := ""
		for _, task := range a.Tasks {
			if task.Block != "tgo" {
				continue
			}
			v, _ := svc.Task(ctx, "me", a.ID, task.ID)
			if id := v.Question.SharedID; id != prev && materials[id] > 0 {
				t.Fatalf("материал %s не подряд", id)
			}
			prev = v.Question.SharedID
			materials[prev]++
		}
		if len(materials) != 5 { // 30 заданий: по одному тексту с 6 вопросами из каждой темы
			t.Fatalf("текстов: %v", materials)
		}
	}
}

func TestVariantSkipsMultipleInSingleBlocks(t *testing.T) {
	alg, db := pool("algorithms", 2, 40), pool("databases", 1, 20)
	for i := range 40 {
		alg[i].Kind = "multiple"
	}
	for i := range db {
		db[i].Kind = "multiple"
	}
	svc := kt.New(kttest.New(append(alg, db...)...), config(t))
	n := map[string]int{}
	a := start(t, svc, "profile")
	for _, task := range a.Tasks {
		v, _ := svc.Task(ctx, "me", a.ID, task.ID)
		n[task.Block+" "+v.Question.Kind]++
	}
	if n["algorithms multiple"] != 0 || n["algorithms single"] != 30 || n["databases multiple"] != 20 {
		t.Fatalf("виды вопросов: %v", n)
	}
}

func TestVariantPrefersFreshQuestions(t *testing.T) {
	st := kttest.New(append(pool("algorithms", 3, 20), pool("databases", 2, 20)...)...)
	svc := kt.New(st, config(t))
	first := start(t, svc, "profile")
	answer(t, svc, first, map[string]int{"algorithms": 30, "databases": 20}, nil)
	if _, err := svc.Finish(ctx, "me", first.ID); err != nil {
		t.Fatal(err)
	}
	for _, task := range start(t, svc, "profile").Tasks {
		if st.Answered("me", task.ID) != 0 {
			t.Fatalf("задание %s уже было, хотя новых хватает", task.ID)
		}
	}
}

func TestVariantWithFewQuestions(t *testing.T) {
	svc := kt.New(kttest.New(pool("databases", 1, 4)...), config(t))
	a := start(t, svc, "profile")
	if len(a.Tasks) != 4 || a.MaxPoints != 8 || !a.Partial {
		t.Fatalf("неполный вариант: %d заданий, максимум %d, partial %v", len(a.Tasks), a.MaxPoints, a.Partial)
	}
	if l, _, err := svc.List(ctx, "me"); err != nil || len(l) != 1 || !l[0].Partial || l[0].MaxPoints != 8 {
		t.Fatalf("неполный в истории: %+v, %v", l, err)
	}
	answer(t, svc, a, map[string]int{"databases": 4}, nil)
	r, err := svc.Finish(ctx, "me", a.ID)
	// пороги пропорциональны (#128): проходной ⌈30×8/70⌉ = 4, блок баз ⌈7×4/20⌉ = 2, блок без заданий — 0
	if err != nil || r.Total != 8 || r.MaxPoints != 8 || !r.Partial || r.PassPoints != 4 || !r.Passed {
		t.Fatalf("итог неполного: %+v, %v", r, err)
	}
	want := []kt.BlockResult{
		{ID: "algorithms", Title: "Алгоритмы и структуры данных", Threshold: 0, Passed: true, Partial: true},
		{ID: "databases", Title: "Базы данных", Score: 8, Max: 8, Threshold: 2, Passed: true, Partial: true},
	}
	if !slices.Equal(r.Blocks, want) {
		t.Fatalf("блоки неполного: %+v", r.Blocks)
	}
	if _, err := kt.New(kttest.New(), config(t)).Start(ctx, "me", "profile"); !errors.Is(err, kt.ErrNoQuestions) {
		t.Fatalf("без вопросов: %v", err)
	}
	var bad *quiz.InvalidError
	if _, err := svc.Start(ctx, "me", "other"); !errors.As(err, &bad) {
		t.Fatalf("направление: %v", err)
	}
}

func TestOneActiveAttempt(t *testing.T) {
	svc, st := newService(t)
	a := start(t, svc, "profile")
	var active *kt.ActiveError
	if _, err := svc.Start(ctx, "me", "research"); !errors.As(err, &active) || active.AttemptID != a.ID {
		t.Fatalf("вторая попытка: %v", err)
	}
	if _, err := svc.Start(ctx, "other", "research"); err != nil {
		t.Fatalf("другая сессия: %v", err)
	}
	st.Rewind(100 * time.Minute) // время вышло: старая попытка закрывается сама, новую начать можно
	b := start(t, svc, "profile")
	if old, err := svc.Get(ctx, "me", a.ID); err != nil || old.Status != kt.Expired || b.ID == a.ID {
		t.Fatalf("старая попытка: %+v, %v", old.Attempt, err)
	}
}

func TestResultBothTracks(t *testing.T) {
	type block struct {
		score, max, threshold int
		passed                bool
	}
	for _, c := range []struct {
		name, track string
		right       map[string]int
		total, pass int
		passed      bool
		blocks      map[string]block
	}{
		{"всё верно", "research", map[string]int{"english": 50, "tgo": 30, "algorithms": 30, "databases": 20}, 150, 75, true,
			map[string]block{"english": {50, 50, 25, true}, "tgo": {30, 30, 7, true}, "algorithms": {30, 30, 7, true}, "databases": {40, 40, 7, true}}},
		{"ровно порог", "research", map[string]int{"english": 25, "tgo": 14, "algorithms": 28, "databases": 4}, 75, 75, true,
			map[string]block{"english": {25, 50, 25, true}, "tgo": {14, 30, 7, true}, "algorithms": {28, 30, 7, true}, "databases": {8, 40, 7, true}}},
		{"сумма есть, английский ниже порога", "research", map[string]int{"english": 24, "tgo": 30, "algorithms": 30, "databases": 20}, 124, 75, false,
			map[string]block{"english": {24, 50, 25, false}, "tgo": {30, 30, 7, true}, "algorithms": {30, 30, 7, true}, "databases": {40, 40, 7, true}}},
		{"блоки пройдены, суммы нет", "profile", map[string]int{"algorithms": 7, "databases": 11}, 29, 30, false,
			map[string]block{"algorithms": {7, 30, 7, true}, "databases": {22, 40, 7, true}}},
		{"ровно порог", "profile", map[string]int{"algorithms": 8, "databases": 11}, 30, 30, true,
			map[string]block{"algorithms": {8, 30, 7, true}, "databases": {22, 40, 7, true}}},
	} {
		svc, _ := newService(t)
		a := start(t, svc, c.track)
		if _, err := svc.Result(ctx, "me", a.ID); !errors.Is(err, kt.ErrNotFinished) {
			t.Fatalf("итог до завершения: %v", err)
		}
		answer(t, svc, a, c.right, map[string]int{"tgo": 2, "databases": 1})
		r, err := svc.Finish(ctx, "me", a.ID)
		if err != nil {
			t.Fatal(err)
		}
		xp := rewards.KTPointXP * c.total
		if c.passed {
			xp += rewards.KTPassedXP
		}
		if r.Total != c.total || r.PassPoints != c.pass || r.Passed != c.passed || r.Status != kt.Finished || r.Partial || r.Previous != nil || r.XPAwarded != xp {
			t.Errorf("%s, %s: %+v", c.track, c.name, r)
		}
		if len(r.Blocks) != len(c.blocks) {
			t.Errorf("%s, %s: блоков %d", c.track, c.name, len(r.Blocks))
		}
		for _, b := range r.Blocks {
			if got := (block{b.Score, b.Max, b.Threshold, b.Passed}); got != c.blocks[b.ID] || b.Title == "" || b.Partial {
				t.Errorf("%s, %s, %s: %+v", c.track, c.name, b.ID, got)
			}
		}
	}
}

func TestFinishIsIdempotentAndComparesWithPrevious(t *testing.T) {
	svc, _ := newService(t)
	finish := func(track string, right int) kt.Result {
		t.Helper()
		a := start(t, svc, track)
		answer(t, svc, a, map[string]int{"algorithms": right}, nil)
		if _, err := svc.Finish(ctx, "me", a.ID); err != nil {
			t.Fatal(err)
		}
		r, err := svc.Finish(ctx, "me", a.ID) // второй раз — тот же итог
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	finish("profile", 5)
	finish("research", 9)
	if r := finish("profile", 6); r.Total != 6 || r.Previous == nil || *r.Previous != 5 {
		t.Fatalf("сравнение — с прошлой попыткой того же направления: %+v", r)
	}
}

// Время вышло: сервер завершает попытку сам, со временем завершения, равным сроку; сохранённые ответы засчитаны.
func TestExpiry(t *testing.T) {
	svc, st := newService(t)
	a := start(t, svc, "profile")
	answer(t, svc, a, map[string]int{"algorithms": 10, "databases": 10}, nil)
	st.Rewind(100 * time.Minute)

	task := a.Tasks[40].ID
	if _, _, err := svc.Answer(ctx, "me", a.ID, task, kt.Answer{Selected: &[]string{"a"}}); !errors.Is(err, kt.ErrExpired) {
		t.Fatalf("ответ после срока: %v", err)
	}
	if _, err := svc.Listen(ctx, "me", a.ID, task); !errors.Is(err, kt.ErrExpired) {
		t.Fatalf("прослушивание после срока: %v", err)
	}
	got, err := svc.Get(ctx, "me", a.ID)
	if err != nil || got.Status != kt.Expired || got.Remaining != 0 || !got.FinishedAt.Equal(got.DeadlineAt) {
		t.Fatalf("попытка: %+v, %v", got.Attempt, err)
	}
	if r, err := svc.Finish(ctx, "me", a.ID); err != nil || r.Status != kt.Expired || r.Total != 30 || !r.Passed || r.Seconds() != 6000 {
		t.Fatalf("итог: %+v, %v", r, err)
	}
}

// Итог, история и разбор закрывают просроченную попытку сами, даже если её больше не открывали.
func TestExpiryOnAnyRequest(t *testing.T) {
	for name, call := range map[string]func(*kt.Service, string) error{
		"Result": func(s *kt.Service, id string) error { _, err := s.Result(ctx, "me", id); return err },
		"Review": func(s *kt.Service, id string) error { _, err := s.Review(ctx, "me", id, "", false); return err },
		"List": func(s *kt.Service, _ string) error {
			items, _, err := s.List(ctx, "me")
			if err == nil && items[0].Status != kt.Expired {
				return errors.New("в истории попытка ещё идёт")
			}
			return err
		},
	} {
		svc, st := newService(t)
		a := start(t, svc, "profile")
		st.Rewind(2 * time.Hour)
		if err := call(svc, a.ID); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAnswerAndFlag(t *testing.T) {
	svc, _ := newService(t)
	a := start(t, svc, "profile")
	id := a.Tasks[0].ID
	yes, no := true, false
	put := func(ans kt.Answer) kt.TaskState {
		t.Helper()
		s, left, err := svc.Answer(ctx, "me", a.ID, id, ans)
		if err != nil || left <= 0 || s.ID != id || s.Position != 1 || s.Block != "algorithms" {
			t.Fatalf("%+v, %d, %v", s, left, err)
		}
		return s
	}
	if s := put(kt.Answer{Selected: &[]string{"b"}, Flagged: &yes}); !s.Answered || !s.Flagged {
		t.Fatalf("ответ и отметка: %+v", s)
	}
	if s := put(kt.Answer{Flagged: &no}); !s.Answered || s.Flagged {
		t.Fatalf("только отметка: ответ остаётся: %+v", s)
	}
	if v, _ := svc.Task(ctx, "me", a.ID, id); !slices.Equal(v.Selected, []string{"b"}) {
		t.Fatalf("ответ после перезагрузки: %v", v.Selected)
	}
	if s := put(kt.Answer{Selected: &[]string{}}); s.Answered {
		t.Fatalf("ответ снят: %+v", s)
	}
	var bad *quiz.InvalidError
	for _, ans := range []kt.Answer{{}, {Selected: &[]string{"z"}}, {Selected: &[]string{"a", "b"}}} {
		if _, _, err := svc.Answer(ctx, "me", a.ID, id, ans); !errors.As(err, &bad) {
			t.Errorf("%+v: %v", ans, err)
		}
	}
	if _, _, err := svc.Answer(ctx, "me", a.ID, "нет", kt.Answer{Flagged: &yes}); !errors.Is(err, kt.ErrNotFound) {
		t.Errorf("задание не из варианта: %v", err)
	}
	if _, err := svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Answer(ctx, "me", a.ID, id, kt.Answer{Flagged: &yes}); !errors.Is(err, kt.ErrFinished) {
		t.Errorf("после завершения: %v", err)
	}
}

func TestListenLimitAndCalculator(t *testing.T) {
	svc, _ := newService(t)
	a := start(t, svc, "research")
	var listen, other string
	for _, task := range a.Tasks {
		v, err := svc.Task(ctx, "me", a.ID, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		if v.CalculatorAllowed != (task.Block != "english") {
			t.Fatalf("калькулятор в блоке %s: %v", task.Block, v.CalculatorAllowed)
		}
		if v.Question.ListenText != "" {
			listen = task.ID
		} else {
			other = task.ID
		}
	}
	for want := 1; want >= 0; want-- {
		if left, err := svc.Listen(ctx, "me", a.ID, listen); err != nil || left != want {
			t.Fatalf("осталось %d, %v; ожидалось %d", left, err, want)
		}
	}
	if _, err := svc.Listen(ctx, "me", a.ID, listen); !errors.Is(err, kt.ErrListenLimit) {
		t.Fatalf("третье прослушивание: %v", err)
	}
	if v, _ := svc.Task(ctx, "me", a.ID, listen); v.PlaysLeft != 0 || v.MaxPlays != 2 {
		t.Fatalf("после перезагрузки: %d из %d", v.PlaysLeft, v.MaxPlays)
	}
	if _, err := svc.Listen(ctx, "me", a.ID, other); !errors.Is(err, kt.ErrNotFound) {
		t.Fatalf("задание без аудио: %v", err)
	}
}

func TestReview(t *testing.T) {
	svc, _ := newService(t)
	a := start(t, svc, "profile")
	if _, err := svc.Review(ctx, "me", a.ID, "", false); !errors.Is(err, kt.ErrNotFinished) {
		t.Fatalf("до завершения: %v", err)
	}
	answer(t, svc, a, map[string]int{"algorithms": 30, "databases": 18}, map[string]int{"databases": 1})
	if _, err := svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	all, err := svc.Review(ctx, "me", a.ID, "", false)
	if err != nil || len(all) != 50 || !all[0].IsCorrect || all[0].Points != 1 || all[30].Block != "databases" || all[30].Number != 1 || all[30].Points != 2 {
		t.Fatalf("разбор: %d, %v", len(all), err)
	}
	if db, _ := svc.Review(ctx, "me", a.ID, "databases", false); len(db) != 20 {
		t.Fatalf("блок: %d", len(db))
	}
	wrong, _ := svc.Review(ctx, "me", a.ID, "", true)
	if len(wrong) != 2 || wrong[0].Number != 19 || len(wrong[1].Selected) != 0 || wrong[0].IsCorrect {
		t.Fatalf("только ошибки: %+v", wrong)
	}
	var bad *quiz.InvalidError
	if _, err := svc.Review(ctx, "me", a.ID, "physics", false); !errors.As(err, &bad) {
		t.Fatalf("неизвестный блок: %v", err)
	}
}

func TestList(t *testing.T) {
	svc, _ := newService(t)
	first := start(t, svc, "profile")
	answer(t, svc, first, map[string]int{"algorithms": 3}, nil)
	if _, err := svc.Finish(ctx, "me", first.ID); err != nil {
		t.Fatal(err)
	}
	second := start(t, svc, "research")
	items, now, err := svc.List(ctx, "me")
	if err != nil || len(items) != 2 || items[0].ID != second.ID || items[0].Tasks != 130 || items[0].Remaining(now) <= 0 {
		t.Fatalf("история: %+v, %v", items, err)
	}
	if it := items[1]; it.ID != first.ID || it.Total != 3 || it.Answered != 3 || it.Tasks != 50 || it.Passed {
		t.Fatalf("завершённая: %+v", it)
	}
}

func TestForeignAttempt(t *testing.T) {
	svc, _ := newService(t)
	a := start(t, svc, "profile")
	yes := true
	errs := map[string]error{}
	_, errs["Get"] = svc.Get(ctx, "other", a.ID)
	_, errs["Task"] = svc.Task(ctx, "other", a.ID, a.Tasks[0].ID)
	_, _, errs["Answer"] = svc.Answer(ctx, "other", a.ID, a.Tasks[0].ID, kt.Answer{Flagged: &yes})
	_, errs["Listen"] = svc.Listen(ctx, "other", a.ID, a.Tasks[0].ID)
	_, errs["Finish"] = svc.Finish(ctx, "other", a.ID)
	_, errs["Result"] = svc.Result(ctx, "other", a.ID)
	_, errs["Review"] = svc.Review(ctx, "other", a.ID, "", false)
	for name, err := range errs {
		if !errors.Is(err, kt.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestStoreErrorsPassThrough(t *testing.T) {
	svc, st := newService(t)
	a := start(t, svc, "profile")
	boom := errors.New("нет базы")
	st.Err = boom
	yes := true
	errs := map[string]error{}
	_, errs["Start"] = svc.Start(ctx, "me", "profile")
	_, errs["Get"] = svc.Get(ctx, "me", a.ID)
	_, _, errs["List"] = svc.List(ctx, "me")
	_, errs["Task"] = svc.Task(ctx, "me", a.ID, a.Tasks[0].ID)
	_, _, errs["Answer"] = svc.Answer(ctx, "me", a.ID, a.Tasks[0].ID, kt.Answer{Flagged: &yes})
	_, errs["Listen"] = svc.Listen(ctx, "me", a.ID, a.Tasks[0].ID)
	_, errs["Finish"] = svc.Finish(ctx, "me", a.ID)
	_, errs["Result"] = svc.Result(ctx, "me", a.ID)
	_, errs["Review"] = svc.Review(ctx, "me", a.ID, "", false)
	for name, err := range errs {
		if !errors.Is(err, boom) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRemainingRoundsUp(t *testing.T) {
	now := time.Now()
	for left, want := range map[time.Duration]int{time.Second: 1, 200 * time.Millisecond: 1, 1001 * time.Millisecond: 2, 0: 0, -time.Hour: 0} {
		if got := (kt.Attempt{Status: kt.Active, DeadlineAt: now.Add(left)}).Remaining(now); got != want {
			t.Errorf("%v: %d, ожидалось %d", left, got, want)
		}
	}
	if got := (kt.Attempt{Status: kt.Finished, DeadlineAt: now.Add(time.Hour)}).Remaining(now); got != 0 {
		t.Errorf("завершённая: %d", got)
	}
}

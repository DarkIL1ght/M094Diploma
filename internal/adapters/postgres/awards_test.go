package postgres_test

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func notes(t *testing.T, st *postgres.RewardsStore, now time.Time) []rewards.Notification {
	t.Helper()
	ns, err := st.Notifications(context.Background(), "me", now)
	if err != nil {
		t.Fatal(err)
	}
	return ns
}

func noteTypes(ns []rewards.Notification) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = n.Type
		switch n.Type {
		case rewards.NoteAchievement:
			out[i] += ":" + n.Achievement.ID + ":" + rewards.Roman(n.Achievement.Level)
		case rewards.NoteCosmeticUnlocked:
			out[i] += ":" + n.CosmeticID
		}
	}
	return out
}

func seenAll(t *testing.T, st *postgres.RewardsStore, ns []rewards.Notification) {
	t.Helper()
	ids := make([]string, len(ns))
	for i, n := range ns {
		ids[i] = n.ID
	}
	if err := st.MarkSeen(context.Background(), "me", ids, time.Now()); err != nil {
		t.Fatal(err)
	}
}

// Достижение за тест выдаётся один раз, хранится в итоге и приходит уведомлением вместе с XP.
func TestAwardsTestResultAndNotifications(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)

	a := e.start(t, "t-db")
	e.answer(t, a, "q1", "a")
	e.answer(t, a, "q3", "b")
	r, err := e.svc.Finish(ctx, "me", a.ID)
	if err != nil || !reflect.DeepEqual(r.Achievements, []rewards.Unlock{{ID: "tests", Level: 1}}) {
		t.Fatalf("итог: %+v, %v", r, err)
	}
	if again, err := e.svc.Finish(ctx, "me", a.ID); err != nil || !reflect.DeepEqual(again, r) {
		t.Fatalf("повторный итог: %+v, %v", again, err)
	}
	got := notes(t, st, time.Now())
	if want := []string{"xp", "achievement:tests:I"}; !slices.Equal(noteTypes(got), want) || got[0].XP != r.XPAwarded {
		t.Fatalf("уведомления: %v, %+v", noteTypes(got), got)
	}
	// чужие и неизвестные идентификаторы пропускаются, свои отмечаются один раз
	if err := st.MarkSeen(ctx, "other", []string{got[0].ID}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := len(notes(t, st, time.Now())); n != 2 {
		t.Fatalf("чужая сессия отметила уведомления: осталось %d", n)
	}
	if err := st.MarkSeen(ctx, "me", []string{got[0].ID, "01900000-0000-7000-8000-000000000000"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if left := notes(t, st, time.Now()); len(left) != 1 || left[0].ID != got[1].ID {
		t.Fatalf("после отметки: %+v", left)
	}

	// пятый тест — «Тесты» II и бронзовая рамка за него
	for range 4 {
		b := e.start(t, "t-db")
		e.answer(t, b, "q1", "a")
		if _, err := e.svc.Finish(ctx, "me", b.ID); err != nil {
			t.Fatal(err)
		}
	}
	ns := notes(t, st, time.Now())
	if !slices.Contains(noteTypes(ns), "achievement:tests:II") || !slices.Contains(noteTypes(ns), "cosmetic_unlocked:frame-bronze") {
		t.Fatalf("уведомления после пяти тестов: %v", noteTypes(ns))
	}
	unlocked, _, err := st.Cosmetics(ctx, "me")
	if err != nil || !unlocked["frame-bronze"] {
		t.Fatalf("косметика: %v, %v", unlocked, err)
	}
	stats, levels, err := st.Achievements(ctx, "me")
	if err != nil || stats.Tests != 5 || levels["tests"].Level != 2 || levels["correct"].Level != 0 {
		t.Fatalf("достижения: %+v, %+v, %v", stats, levels, err)
	}
	// тест без ответов достижению не засчитывается
	empty := e.start(t, "t-db")
	if r, err := e.svc.Finish(ctx, "me", empty.ID); err != nil || r.Achievements != nil {
		t.Fatalf("пустой тест: %+v, %v", r, err)
	}
	if stats, _, _ := st.Achievements(ctx, "me"); stats.Tests != 5 {
		t.Fatalf("пустой тест посчитан: %+v", stats)
	}
}

// Тест без единой ошибки — скрытое «Без ошибок»; ночью по Казахстану — ещё и «Сова» с узором за неё.
func TestAwardsHiddenAchievements(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	// в t-db 4 вопроса, а для «Без ошибок» нужно 5: добавим пятый
	fs := quizSeed("Агрегаты?")
	qs := string(fs["databases/questions.json"].Data)
	fs["databases/questions.json"].Data = []byte(strings.TrimSuffix(strings.TrimSpace(qs), "]") + `,
		{"ext_id":"q5","topic":"t-db","kind":"single","text_md":"Пятый?","explanation_md":".",
		 "options":[{"ext_id":"a","text_md":"Да","is_correct":true},{"ext_id":"b","text_md":"Нет","is_correct":false}]}]`)
	e.seed(fs)

	a := e.start(t, "t-db")
	for _, q := range []string{"q1", "q2", "q3", "q5"} {
		e.answer(t, a, q, "a")
	}
	e.answer(t, a, "q4", "a", "b")
	r, err := e.svc.Finish(ctx, "me", a.ID)
	if err != nil || r.Correct != 5 || !slices.Contains(r.Achievements, rewards.Unlock{ID: "perfect", Level: 1}) {
		t.Fatalf("тест без ошибок: %+v, %v", r, err)
	}
	// завершение в 02:00 по Казахстану = 21:00 UTC
	exec(t, e.pool, `update test_attempts set finished_at = date_trunc('day', started_at) + interval '21 hours', started_at = date_trunc('day', started_at) + interval '20 hours'`)
	b := e.start(t, "t-db")
	e.answer(t, b, "q1", "a")
	if _, err := e.svc.Finish(ctx, "me", b.ID); err != nil {
		t.Fatal(err)
	}
	stats, levels, err := st.Achievements(ctx, "me")
	if err != nil || stats.NightTests != 1 || levels["night_owl"].Level != 1 || levels["perfect"].Level != 1 {
		t.Fatalf("скрытые: %+v, %+v, %v", stats, levels, err)
	}
	if unlocked, _, _ := st.Cosmetics(ctx, "me"); !unlocked["pattern-4"] {
		t.Fatalf("узор за «Сову» не открыт: %v", unlocked)
	}
}

// Уведомления копятся, пока идёт пробный КТ, и приходят после него; достижения КТ хранятся в его итоге.
func TestAwardsKT(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	svc := e.kt(t)

	a := e.start(t, "t-db")
	e.answer(t, a, "q1", "a")
	if _, err := e.svc.Finish(ctx, "me", a.ID); err != nil {
		t.Fatal(err)
	}
	k := ktStart(t, svc, "research")
	if ns := notes(t, st, time.Now()); len(ns) != 0 {
		t.Fatalf("во время КТ: %v", noteTypes(ns))
	}
	ktAnswer(t, svc, k, "q1", "a")
	r, err := svc.Finish(ctx, "me", k.ID)
	if err != nil || r.Status != kt.Finished || !slices.Contains(r.Achievements, rewards.Unlock{ID: "kt", Level: 1}) {
		t.Fatalf("итог КТ: %+v, %v", r, err)
	}
	if again, err := svc.Result(ctx, "me", k.ID); err != nil || !reflect.DeepEqual(again.Achievements, r.Achievements) {
		t.Fatalf("повторный итог КТ: %+v, %v", again.Achievements, err)
	}
	if ns := noteTypes(notes(t, st, time.Now())); !slices.Contains(ns, "achievement:tests:I") || !slices.Contains(ns, "achievement:kt:I") {
		t.Fatalf("после КТ: %v", ns)
	}
}

// Отметка раздела: «Учёба» I и узор за неё; предмет из сундука выдаётся один раз и не повторяется.
func TestAwardsSectionAndChest(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	if _, err := e.st.MarkStudied(ctx, "me", "s-quick", true, day17); err != nil {
		t.Fatal(err)
	}
	if ns := noteTypes(notes(t, st, day17)); !slices.Equal(ns, []string{"xp", "achievement:sections:I", "cosmetic_unlocked:pattern-2"}) {
		t.Fatalf("после раздела: %v", ns)
	}
	// снятие и новая отметка не выдают достижение второй раз
	if _, err := e.st.MarkStudied(ctx, "me", "s-quick", false, day17); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.MarkStudied(ctx, "me", "s-quick", true, day17); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e.pool, `select count(*)::int from notifications where type = 'achievement'`); n != 1 {
		t.Fatalf("уведомлений о достижениях: %d", n)
	}

	var got []string
	for d := range 5 {
		if _, err := st.Daily(ctx, "me", at(d)); err != nil {
			t.Fatal(err)
		}
		exec(t, e.pool, `update daily_tasks set progress = target, done_at = now() where day = $1`, rewards.Day(at(d)))
		id, err := st.OpenChest(ctx, "me", at(d), rewards.ChestXP)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if want := []string{"accent-6", "accent-8", "pattern-3", "", ""}; !slices.Equal(got, want) {
		t.Fatalf("из сундуков: %q", got)
	}
	if n := count(t, e.pool, `select count(*)::int from daily_chests where cosmetic_id is not null`); n != 3 {
		t.Fatalf("сундуков с предметом: %d", n)
	}
}

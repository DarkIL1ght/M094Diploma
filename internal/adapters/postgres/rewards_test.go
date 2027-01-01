package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// checkXP сверяет XP пользователя me и инвариант схемы: progress.xp равен сумме xp_daily.
func checkXP(t *testing.T, pool *pgxpool.Pool, want int) {
	t.Helper()
	total := count(t, pool, `select coalesce((select xp from progress where session_id = 'me'), 0)::int`)
	days := count(t, pool, `select coalesce(sum(xp), 0)::int from xp_daily where session_id = 'me'`)
	if total != want || days != want {
		t.Fatalf("XP %d, по дням %d, ожидалось %d", total, days, want)
	}
}

func profileOf(t *testing.T, st *postgres.RewardsStore, now time.Time) profile.Profile {
	t.Helper()
	p, err := st.Profile(context.Background(), "me", now)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func setGoal(t *testing.T, st *postgres.RewardsStore, kind string, value int, now time.Time) {
	t.Helper()
	if _, err := st.UpdateSettings(context.Background(), "me", profile.Patch{Goal: &rewards.Goal{Type: kind, Value: value}}, now); err != nil {
		t.Fatal(err)
	}
}

// day17 — 17 ноября 2026, 15:00 по Казахстану; at сдвигает его на d суток.
var day17 = time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)

func at(d int) time.Time { return day17.AddDate(0, 0, d) }

func TestRewardsNewUserHasDefaults(t *testing.T) {
	e := newStudyEnv(t)
	st := postgres.NewRewardsStore(e.pool)
	if p := profileOf(t, st, day17); p != profile.Default() {
		t.Fatalf("профиль нового пользователя: %+v", p)
	}
	d, err := st.Daily(context.Background(), "me", day17)
	if err != nil || len(d.Tasks) != rewards.TasksPerDay || d.Goal != profile.Default().Settings.Goal || d.XP != 0 || d.Chest() != rewards.ChestLocked {
		t.Fatalf("день нового пользователя: %+v, %v", d, err)
	}
	// просмотр главной — ещё не прогресс: иначе очистка не удаляла бы пустые сессии
	if n := count(t, e.pool, `select (select count(*) from progress) + (select count(*) from xp_daily)`); n != 0 {
		t.Fatalf("строк прогресса: %d", n)
	}
}

func TestRewardsTestXPOnceAndResultIsStable(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	exec(t, e.pool, `insert into progress (session_id, xp) values ('me', 40)`)
	exec(t, e.pool, `insert into xp_daily (session_id, day, xp) values ('me', '2026-01-01', 40)`)

	a := e.start(t, "t-db")
	e.answer(t, a, "q1", "a")
	e.answer(t, a, "q2", "a")
	e.answer(t, a, "q3", "b")
	e.answer(t, a, "q4", "a", "b")
	results, errs := make([]quiz.Result, 8), make([]error, 8)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i], errs[i] = e.svc.Finish(ctx, "me", a.ID) })
	}
	wg.Wait()
	for i, r := range results {
		if errs[i] != nil || !reflect.DeepEqual(r, results[0]) {
			t.Fatalf("завершение %d: %+v, %v", i, r, errs[i])
		}
	}
	if r := results[0]; r.XPAwarded != 20 || r.XPBefore != 40 || r.XPAfter != 60 {
		t.Fatalf("итог: %+v", r)
	}
	checkXP(t, e.pool, 60)
	d, err := st.Daily(ctx, "me", time.Now())
	want := []rewards.Task{{Kind: rewards.SolveQuestions, Target: 10, Progress: 4, XP: 20},
		{Kind: rewards.CorrectAnswers, Target: 15, Progress: 3, XP: 20}, {Kind: rewards.FinishTests, Target: 2, Progress: 1, XP: 20}}
	if err != nil || !slices.Equal(d.Tasks, want) { // в quizSeed один раздел, поэтому «Изучить 2 раздела» не выдаётся
		t.Fatalf("задания: %+v, %v", d.Tasks, err)
	}

	// XP вырос после теста, а его итог остаётся прежним
	b := e.start(t, "t-db")
	e.answer(t, b, "q1", "a")
	second, err := e.svc.Finish(ctx, "me", b.ID) // на q1 уже отвечали верно: только 20 за «Завершить 2 теста»
	if err != nil || second.XPAwarded != 0 || second.XPBefore != 60 || second.XPAfter != 80 {
		t.Fatalf("второй тест: %+v, %v", second, err)
	}
	if again, err := e.svc.Finish(ctx, "me", a.ID); err != nil || !reflect.DeepEqual(again, results[0]) {
		t.Fatalf("итог первого теста изменился: %+v, %v", again, err)
	}
	checkXP(t, e.pool, 80)
	if p := profileOf(t, st, time.Now()); p.XP != 80 {
		t.Fatalf("профиль: %+v", p)
	}
}

// Пересдача того же теста: XP только за первый верный ответ на вопрос, иначе его можно было бы набирать без конца.
// Задания дня считают все ответы.
func TestRewardsRetakeGivesXPOnlyForFirstCorrect(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	take := func(q3 string) quiz.Result {
		t.Helper()
		a := e.start(t, "t-db")
		e.answer(t, a, "q1", "a")
		e.answer(t, a, "q2", "a")
		e.answer(t, a, "q3", q3)
		e.answer(t, a, "q4", "a", "b")
		r, err := e.svc.Finish(ctx, "me", a.ID)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	if r := take("b"); r.Correct != 3 || r.XPAwarded != 20 || r.XPAfter != 20 { // 3 верных впервые и 5 за все ответы
		t.Fatalf("первая попытка: %+v", r)
	}
	if r := take("b"); r.Correct != 3 || r.XPAwarded != 0 || r.XPAfter != 40 { // только 20 за «Завершить 2 теста»
		t.Fatalf("та же попытка ещё раз: %+v", r)
	}
	// q3 впервые верно и 5 за все ответы, плюс 20 за «Решить 10 вопросов»
	if r := take("a"); r.Correct != 4 || r.XPAwarded != 10 || r.XPAfter != 70 {
		t.Fatalf("исправлен один ответ: %+v", r)
	}
	for i := range 3 {
		if r := take("a"); r.XPAwarded != 0 {
			t.Fatalf("пересдача %d принесла XP: %+v", i, r)
		}
	}
	// 20 за пятую попытку — «Ответить верно на 15»; каждое задание принесло XP один раз
	checkXP(t, e.pool, 90)
	d, err := st.Daily(ctx, "me", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range d.Tasks {
		if !task.Done() {
			t.Fatalf("задание не засчитано: %+v", task)
		}
	}
}

// Разные события одного пользователя идут одновременно: ни одно начисление не теряется и не повторяется.
func TestRewardsConcurrentEventsAddUp(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var awarded atomic.Int64
	for _, id := range []string{"s-bubble", "s-quick", "s-merge", "s-bfs"} {
		for range 4 {
			wg.Go(func() {
				xp, err := e.st.MarkStudied(ctx, "me", id, true, day17)
				if err != nil {
					t.Error(err)
				}
				awarded.Add(int64(xp))
			})
		}
	}
	wg.Wait()
	if awarded.Load() != 40 {
		t.Fatalf("за четыре раздела начислено %d", awarded.Load())
	}
	tasks := count(t, e.pool, `select coalesce(sum(xp) filter (where done_at is not null), 0)::int from daily_tasks where session_id = 'me'`)
	checkXP(t, e.pool, 40+tasks)
	if n := count(t, e.pool, `select minutes from xp_daily where session_id = 'me'`); n != 4 {
		t.Fatalf("минут %d", n)
	}
}

// Начисление не удалось — нет и отметки: повторный запрос даст XP.
func TestRewardsRollBackWithTheMark(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	exec(t, e.pool, `alter table xp_daily rename to xp_daily_off`)
	if _, err := e.st.MarkStudied(ctx, "me", "s-quick", true, day17); err == nil {
		t.Fatal("ожидалась ошибка начисления")
	}
	if n := count(t, e.pool, `select count(*) from section_marks`); n != 0 {
		t.Fatalf("отметка осталась без XP: %d", n)
	}
	exec(t, e.pool, `alter table xp_daily_off rename to xp_daily`)
	if xp, err := e.st.MarkStudied(ctx, "me", "s-quick", true, day17); err != nil || xp != rewards.SectionXP {
		t.Fatalf("повтор: %d, %v", xp, err)
	}
}

func TestRewardsStreakByDays(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	setGoal(t, st, rewards.GoalXP, 10, day17)
	mark := func(id string, now time.Time) {
		t.Helper()
		if _, err := e.st.MarkStudied(ctx, "me", id, true, now); err != nil {
			t.Fatal(err)
		}
	}
	want := func(now time.Time, streak, best int) {
		t.Helper()
		if p := profileOf(t, st, now); p.Streak != streak || p.BestStreak != best {
			t.Fatalf("%s: серия %d, рекорд %d, ожидалось %d и %d", now, p.Streak, p.BestStreak, streak, best)
		}
	}
	mark("s-bubble", time.Date(2026, 11, 17, 18, 59, 0, 0, time.UTC)) // 23:59 17-го в Казахстане
	mark("s-quick", time.Date(2026, 11, 17, 19, 1, 0, 0, time.UTC))   // 00:01 18-го
	want(at(1), 2, 2)
	want(at(2), 2, 2) // 19-го ещё можно продолжить
	want(at(3), 0, 2) // 19-е пропущено
	mark("s-merge", at(3))
	want(at(3), 1, 2)
}

// Цель уменьшили, и сегодня она уже выполнена: день засчитывается сразу и один раз.
func TestRewardsLowerGoalCountsTheDay(t *testing.T) {
	e := newStudyEnv(t)
	st := postgres.NewRewardsStore(e.pool)
	if _, err := e.st.MarkStudied(context.Background(), "me", "s-quick", true, day17); err != nil {
		t.Fatal(err)
	}
	if p := profileOf(t, st, day17); p.Streak != 0 {
		t.Fatalf("цель 30 минут не выполнена: %+v", p)
	}
	for range 2 {
		setGoal(t, st, rewards.GoalXP, 10, day17)
		if p := profileOf(t, st, day17); p.Streak != 1 || p.XP != 10 {
			t.Fatalf("после смены цели: %+v", p)
		}
	}
}

func TestRewardsDailyTasksAreStable(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	var wg sync.WaitGroup
	days := make([]rewards.Daily, 8)
	for i := range days {
		wg.Go(func() {
			var err error
			if days[i], err = st.Daily(ctx, "me", day17); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for i, d := range days {
		if !slices.Equal(d.Tasks, days[0].Tasks) || len(d.Tasks) != rewards.TasksPerDay {
			t.Fatalf("запрос %d: %+v", i, d.Tasks)
		}
	}
	if n := count(t, e.pool, `select count(*) from daily_tasks`); n != rewards.TasksPerDay {
		t.Fatalf("строк заданий: %d", n)
	}
	if _, err := st.Daily(ctx, "me", at(1)); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e.pool, `select count(*) from daily_tasks`); n != 2*rewards.TasksPerDay {
		t.Fatalf("на следующий день — новые задания: %d", n)
	}
}

func TestRewardsChestOpensOnce(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	if _, err := st.OpenChest(ctx, "me", day17, rewards.ChestXP); !errors.Is(err, rewards.ErrChestNotReady) {
		t.Fatalf("заданий ещё нет: %v", err)
	}
	if _, err := st.Daily(ctx, "me", day17); err != nil {
		t.Fatal(err)
	}
	exec(t, e.pool, `update daily_tasks set progress = target, done_at = now() where position < 3`)
	if _, err := st.OpenChest(ctx, "me", day17, rewards.ChestXP); !errors.Is(err, rewards.ErrChestNotReady) {
		t.Fatalf("выполнены не все: %v", err)
	}
	exec(t, e.pool, `update daily_tasks set progress = target, done_at = now()`)
	if d, _ := st.Daily(ctx, "me", day17); d.Chest() != rewards.ChestReady {
		t.Fatalf("сундук: %s", d.Chest())
	}

	var wg sync.WaitGroup
	var opened atomic.Int64
	for range 8 {
		wg.Go(func() {
			switch id, err := st.OpenChest(ctx, "me", day17, rewards.ChestXP); {
			case err == nil:
				opened.Add(1)
				if id != "accent-6" { // первый предмет из сундука по каталогу
					t.Errorf("из сундука выпало %q", id)
				}
			case !errors.Is(err, rewards.ErrChestNotReady):
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if opened.Load() != 1 {
		t.Fatalf("сундук открыт %d раз", opened.Load())
	}
	checkXP(t, e.pool, rewards.ChestXP)
	if d, _ := st.Daily(ctx, "me", day17); d.Chest() != rewards.ChestOpened || d.XP != rewards.ChestXP {
		t.Fatalf("после открытия: %+v", d)
	}
	if _, err := st.OpenChest(ctx, "me", at(1), rewards.ChestXP); !errors.Is(err, rewards.ErrChestNotReady) {
		t.Fatalf("вчерашние задания не открывают сегодняшний сундук: %v", err)
	}
}

// XP за КТ начисляется один раз; у просроченной попытки — в день срока, а не в день запроса, который её закрыл.
func TestRewardsKT(t *testing.T) {
	e := newQuizEnv(t)
	ctx := context.Background()
	svc := e.kt(t)
	a := ktStart(t, svc, "research")
	ktAnswer(t, svc, a, "q-en", "a") // 1 балл
	ktAnswer(t, svc, a, "q1", "a")   // 2 балла
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if r, err := svc.Finish(ctx, "me", a.ID); err != nil || r.Total != 3 || r.XPAwarded != 6 {
				t.Errorf("завершение: %+v, %v", r, err)
			}
		})
	}
	wg.Wait()
	checkXP(t, e.pool, 6)

	b := ktStart(t, svc, "research")
	ktAnswer(t, svc, b, "q1", "a")
	e.rewind(t, 72*time.Hour)
	r, err := svc.Result(ctx, "me", b.ID)
	if err != nil || r.Status != kt.Expired || r.XPAwarded != 4 {
		t.Fatalf("просроченная попытка: %+v, %v", r, err)
	}
	checkXP(t, e.pool, 10)
	var xp, minutes int
	if err := e.pool.QueryRow(ctx, `select xp, minutes from xp_daily where session_id = 'me' and day = $1`, rewards.Day(r.DeadlineAt)).
		Scan(&xp, &minutes); err != nil || xp != 4 || minutes != 2 { // один ответ — не больше двух минут, а не все 235
		t.Fatalf("день срока: %d XP, %d мин, %v", xp, minutes, err)
	}
}

func TestSettingsUpdate(t *testing.T) {
	e := newStudyEnv(t)
	ctx := context.Background()
	st := postgres.NewRewardsStore(e.pool)
	ptr := func(s string) *string { return &s }
	yes, exam := true, time.Date(2027, 6, 15, 0, 0, 0, 0, time.UTC)
	examPtr := &exam

	got, err := st.UpdateSettings(ctx, "me", profile.Patch{Theme: ptr("dark"), Onboarded: &yes, ExamDate: &examPtr}, day17)
	if err != nil || got.Theme != "dark" || got.ExamDate == nil || !got.ExamDate.Equal(exam) || got.Accent != "accent-1" || got.Goal.Value != 30 {
		t.Fatalf("настройки: %+v, %v", got, err)
	}
	if p := profileOf(t, st, day17); !p.Onboarded || p.Settings.Theme != "dark" || p.Settings.ExamDate == nil || !p.Settings.ExamDate.Equal(exam) {
		t.Fatalf("профиль: %+v", p)
	}
	if other, err := st.Profile(ctx, "other", day17); err != nil || other != profile.Default() {
		t.Fatalf("чужой профиль: %+v, %v", other, err)
	}

	// закрытая косметика: не меняется ничего
	frame := ptr("frame-gold")
	locked := profile.Patch{Theme: ptr("light"), Accent: ptr("accent-3"), AvatarFrame: &frame}
	if _, err := st.UpdateSettings(ctx, "me", locked, day17); !errors.Is(err, profile.ErrLocked) {
		t.Fatalf("закрытая косметика: %v", err)
	}
	exec(t, e.pool, `insert into cosmetic_unlocks (session_id, cosmetic_id, unlocked_at) values ('me', 'accent-3', now()), ('other', 'frame-gold', now())`)
	if _, err := st.UpdateSettings(ctx, "me", locked, day17); !errors.Is(err, profile.ErrLocked) {
		t.Fatalf("рамка открыта у другого: %v", err)
	}
	if p := profileOf(t, st, day17); p.Settings.Theme != "dark" || p.Settings.Accent != "accent-1" {
		t.Fatalf("отказ изменил настройки: %+v", p.Settings)
	}
	exec(t, e.pool, `insert into cosmetic_unlocks (session_id, cosmetic_id, unlocked_at) values ('me', 'frame-gold', now())`)
	if got, err := st.UpdateSettings(ctx, "me", locked, day17); err != nil || got.Accent != "accent-3" || got.AvatarFrame == nil || *got.AvatarFrame != "frame-gold" {
		t.Fatalf("открытая косметика: %+v, %v", got, err)
	}

	// одновременные изменения разных полей не затирают друг друга; null стирает дату и рамку
	var noDate *time.Time
	var noFrame *string
	var wg sync.WaitGroup
	for _, p := range []profile.Patch{{Theme: ptr("system")}, {FocusMode: &yes}, {ExamDate: &noDate}, {AvatarFrame: &noFrame},
		{Accent: ptr("accent-1")}, {Goal: &rewards.Goal{Type: rewards.GoalXP, Value: 100}}} {
		wg.Go(func() {
			if _, err := st.UpdateSettings(ctx, "me", p, day17); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	want := profile.Default().Settings
	want.FocusMode, want.Goal = true, rewards.Goal{Type: rewards.GoalXP, Value: 100}
	if p := profileOf(t, st, day17); p.Settings != want {
		t.Fatalf("настройки: %+v, ожидалось %+v", p.Settings, want)
	}
}

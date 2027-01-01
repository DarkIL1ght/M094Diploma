package rewards_test

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func date(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

func TestLevels(t *testing.T) {
	for _, c := range []struct{ xp, level, next int }{
		{0, 1, 50}, {49, 1, 1}, {50, 2, 100}, {149, 2, 1}, {150, 3, 150},
		{1240, 7, 160}, {1285, 7, 115}, // примеры Me и TestResult в контракте
		{1399, 7, 1}, {1400, 8, 400},
	} {
		if l, n := rewards.Level(c.xp), rewards.XPToNext(c.xp); l != c.level || n != c.next {
			t.Errorf("%d XP: уровень %d, до следующего %d; ожидалось %d и %d", c.xp, l, n, c.level, c.next)
		}
	}
}

// Сутки меняются в полночь по Казахстану (UTC+5), в каком бы поясе ни пришло время.
func TestDayIsKazakhstanTime(t *testing.T) {
	for _, c := range []struct {
		at   string
		want time.Time
	}{
		{"2026-11-17T18:59:59Z", date(17)},
		{"2026-11-17T19:00:00Z", date(18)},
		{"2026-11-18T01:00:00+06:00", date(18)},
		{"2026-11-17T23:59:59+05:00", date(17)},
	} {
		at, err := time.Parse(time.RFC3339, c.at)
		if err != nil {
			t.Fatal(err)
		}
		if got := rewards.Day(at); !got.Equal(c.want) {
			t.Errorf("%s: день %s, ожидался %s", c.at, got.Format(time.DateOnly), c.want.Format(time.DateOnly))
		}
	}
}

func TestEvents(t *testing.T) {
	start := date(17)
	after := func(d time.Duration) time.Time { return start.Add(d) }
	tasks := func(solved, correct, tests int) map[string]int {
		m := map[string]int{rewards.SolveQuestions: solved, rewards.CorrectAnswers: correct}
		if tests > 0 {
			m[rewards.FinishTests] = tests
		}
		return m
	}
	for _, c := range []struct {
		name        string
		got         rewards.Event
		xp, minutes int
		tasks       map[string]int
	}{
		{"8 из 10, как в контракте", rewards.TestFinished(start, after(372*time.Second), 10, 8, 8, 10), 45, 6, tasks(10, 8, 1)},
		{"не все отвечены", rewards.TestFinished(start, after(3*time.Minute), 9, 8, 8, 10), 40, 3, tasks(9, 8, 1)},
		{"все неверно", rewards.TestFinished(start, after(time.Minute), 10, 0, 0, 10), 0, 1, tasks(10, 0, 1)},
		{"пустой тест не награждается", rewards.TestFinished(start, after(time.Hour), 0, 0, 0, 10), 0, 0, tasks(0, 0, 0)},
		{"вкладку оставили на ночь", rewards.TestFinished(start, after(9*time.Hour), 10, 10, 10, 10), 55, 20, tasks(10, 10, 1)},
		{"часы сервера сдвинулись назад", rewards.TestFinished(start, after(-time.Minute), 1, 1, 1, 1), 10, 0, tasks(1, 1, 1)},
		{"пересдача: всё уже было верно", rewards.TestFinished(start, after(372*time.Second), 10, 10, 0, 10), 0, 6, tasks(10, 10, 1)},
		{"пересдача: два верных впервые", rewards.TestFinished(start, after(372*time.Second), 10, 9, 2, 10), 15, 6, tasks(10, 9, 1)},
		{"КТ сдан", rewards.KTFinished(start, after(200*time.Minute), 120, 90, 98, true), 296, 200, tasks(120, 90, 0)},
		{"КТ не сдан", rewards.KTFinished(start, after(235*time.Minute), 5, 4, 4, false), 8, 10, tasks(5, 4, 0)},
		{"КТ бросили сразу", rewards.KTFinished(start, after(235*time.Minute), 0, 0, 0, false), 0, 0, tasks(0, 0, 0)},
		{"короткий раздел", rewards.SectionStudied(start, 10), 10, 1, map[string]int{rewards.StudySections: 1}},
		{"раздел без текста", rewards.SectionStudied(start, 0), 10, 1, map[string]int{rewards.StudySections: 1}},
		{"раздел подлиннее", rewards.SectionStudied(start, 3001), 10, 4, map[string]int{rewards.StudySections: 1}},
		{"очень длинный раздел", rewards.SectionStudied(start, 1_000_000), 10, 15, map[string]int{rewards.StudySections: 1}},
	} {
		if c.got.XP != c.xp || c.got.Minutes != c.minutes || !maps.Equal(c.got.Tasks, c.tasks) {
			t.Errorf("%s: %+v, ожидалось %d XP, %d мин, %v", c.name, c.got, c.xp, c.minutes, c.tasks)
		}
	}
}

func TestApplyCompletesTaskOnce(t *testing.T) {
	s := rewards.State{Goal: rewards.Goal{Type: rewards.GoalXP, Value: 600}, Day: date(17), Tasks: []rewards.Task{
		{Kind: rewards.SolveQuestions, Target: 10, Progress: 5, XP: 20}, {Kind: rewards.FinishTests, Target: 2, XP: 20}}}
	e := rewards.TestFinished(date(17), date(17), 7, 1, 1, 10)

	first := rewards.Apply(s, e)
	if first.XP != 25 || first.DayXP != 25 || first.Tasks[0].Progress != 10 || !first.Tasks[0].Done() || first.Tasks[1].Progress != 1 {
		t.Fatalf("после первого теста: %+v", first)
	}
	if s.Tasks[0].Progress != 5 {
		t.Fatal("Apply изменил исходное состояние")
	}
	second := rewards.Apply(first, e) // первое задание уже выполнено, теперь — второе
	if second.XP != 50 || second.Tasks[0].Progress != 10 || !second.Tasks[1].Done() {
		t.Fatalf("после второго теста: %+v", second)
	}
	if third := rewards.Apply(second, e); third.XP != 55 {
		t.Fatalf("задания принесли XP повторно: %+v", third)
	}
}

func TestStreak(t *testing.T) {
	goal := rewards.Goal{Type: rewards.GoalXP, Value: 10}
	apply := func(s rewards.State, day, xp int) rewards.State {
		if !s.Day.Equal(date(day)) {
			s.Day, s.DayXP, s.DayMinutes = date(day), 0, 0
		}
		return rewards.Apply(s, rewards.Event{XP: xp})
	}
	s := rewards.State{Goal: goal}
	for i, c := range []struct{ day, xp, streak, best int }{
		{1, 9, 0, 0},   // цель не выполнена
		{1, 1, 1, 1},   // выполнена
		{1, 100, 1, 1}, // тот же день второй раз не засчитывается
		{2, 10, 2, 2},
		{3, 5, 2, 2},
		{3, 5, 3, 3},
		{5, 10, 1, 3}, // день 4 пропущен
		{4, 10, 1, 3}, // просроченный КТ за прошедший день: серия не меняется
		{6, 10, 2, 3},
	} {
		if s = apply(s, c.day, c.xp); s.Streak != c.streak || s.BestStreak != c.best {
			t.Fatalf("шаг %d: серия %d, рекорд %d, ожидалось %d и %d", i, s.Streak, s.BestStreak, c.streak, c.best)
		}
	}
	if got := []int{rewards.CurrentStreak(2, date(6), date(6)), rewards.CurrentStreak(2, date(6), date(7)),
		rewards.CurrentStreak(2, date(6), date(8)), rewards.CurrentStreak(0, time.Time{}, date(8))}; !slices.Equal(got, []int{2, 2, 0, 0}) {
		t.Fatalf("серия сегодня, завтра, послезавтра и без занятий: %v", got)
	}
}

func TestGoalInMinutes(t *testing.T) {
	s := rewards.State{Goal: rewards.Goal{Type: rewards.GoalMinutes, Value: 30}, Day: date(1), DayMinutes: 29}
	if got := rewards.Apply(s, rewards.Event{XP: 500}); got.Streak != 0 {
		t.Fatalf("цель в минутах засчитана по XP: %+v", got)
	}
	if got := rewards.Apply(s, rewards.Event{Minutes: 1}); got.Streak != 1 || got.DayMinutes != 30 {
		t.Fatalf("30 минут: %+v", got)
	}
}

func TestPickTasks(t *testing.T) {
	variants := map[string]bool{}
	for d := range 30 {
		tasks := rewards.PickTasks("me", date(d+1), 100)
		if len(tasks) != rewards.TasksPerDay || !slices.Equal(tasks, rewards.PickTasks("me", date(d+1), 100)) {
			t.Fatalf("день %d: %+v", d+1, tasks)
		}
		variants[fmt.Sprint(tasks)] = true
		for _, task := range rewards.PickTasks("me", date(d+1), 1) {
			if task.Kind == rewards.StudySections {
				t.Fatal("выдано «Изучить 2 раздела», а не изучен один")
			}
		}
		if n := len(rewards.PickTasks("me", date(d+1), 0)); n != rewards.TasksPerDay {
			t.Fatalf("всё изучено: заданий %d", n)
		}
	}
	if len(variants) < 2 {
		t.Fatal("за месяц задания ни разу не поменялись")
	}
	titles := map[string]string{rewards.SolveQuestions: "Решить 10 вопросов", rewards.CorrectAnswers: "Ответить верно на 15 вопросов",
		rewards.FinishTests: "Завершить 2 теста", rewards.StudySections: "Изучить 2 раздела"}
	for _, task := range append(rewards.PickTasks("me", date(1), 100), rewards.PickTasks("me", date(1), 0)...) {
		if task.Title() != titles[task.Kind] || task.XP != rewards.DailyTaskXP || task.Done() {
			t.Errorf("задание: %+v «%s»", task, task.Title())
		}
	}
}

func TestDailyProgressAndChest(t *testing.T) {
	done, open := rewards.Task{Target: 2, Progress: 2}, rewards.Task{Target: 2, Progress: 1}
	minutes, xp := rewards.Goal{Type: rewards.GoalMinutes, Value: 30}, rewards.Goal{Type: rewards.GoalXP, Value: 50}
	for _, c := range []struct {
		name                 string
		d                    rewards.Daily
		value, percent, done int
		chest                string
	}{
		{"минуты", rewards.Daily{Goal: minutes, XP: 500, Minutes: 18, Tasks: []rewards.Task{done, open}}, 18, 60, 1, rewards.ChestLocked},
		{"больше цели", rewards.Daily{Goal: xp, XP: 80, Tasks: []rewards.Task{done, done}}, 80, 100, 2, rewards.ChestReady},
		{"открыт", rewards.Daily{Goal: xp, Tasks: []rewards.Task{done}, ChestOpened: true}, 0, 0, 1, rewards.ChestOpened},
		{"без заданий", rewards.Daily{Goal: xp}, 0, 0, 0, rewards.ChestLocked},
	} {
		if c.d.Value() != c.value || c.d.Percent() != c.percent || c.d.TasksDone() != c.done || c.d.Chest() != c.chest {
			t.Errorf("%s: %d, %d%%, заданий %d, сундук %s", c.name, c.d.Value(), c.d.Percent(), c.d.TasksDone(), c.d.Chest())
		}
	}
}

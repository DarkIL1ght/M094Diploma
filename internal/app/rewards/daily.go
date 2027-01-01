package rewards

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"
	"time"
)

// Виды заданий дня — daily_tasks.kind.
const (
	SolveQuestions = "solve_questions"
	CorrectAnswers = "correct_answers"
	FinishTests    = "finish_tests"
	StudySections  = "study_sections"
)

// TasksPerDay — заданий в день.
const TasksPerDay = 3

// catalog — все задания: target и как задание называется. Число в названии — из сохранённого задания, поэтому правка
// target не меняет уже выданные. Склонение рассчитано на нынешние числа.
var catalog = []struct {
	kind   string
	target int
	title  string
}{
	{SolveQuestions, 10, "Решить %d вопросов"},
	{CorrectAnswers, 15, "Ответить верно на %d вопросов"},
	{FinishTests, 2, "Завершить %d теста"},
	{StudySections, 2, "Изучить %d раздела"},
}

// Task — задание дня. Progress не больше Target.
type Task struct {
	Kind             string
	Target, Progress int
	XP               int
}

// Done — задание выполнено.
func (t Task) Done() bool { return t.Progress >= t.Target }

// Title — текст задания.
func (t Task) Title() string {
	for _, c := range catalog {
		if c.kind == t.Kind {
			return fmt.Sprintf(c.title, t.Target)
		}
	}
	return t.Kind // задание убрали из каталога, пока оно было выдано
}

// PickTasks выбирает задания дня: одни и те же для той же сессии и дня. unstudied — сколько у пользователя неизученных
// разделов: если их не хватит, задание «Изучить разделы» не выдаётся — выполнить его было бы нельзя.
func PickTasks(sessionID string, day time.Time, unstudied int) []Task {
	var fit []Task
	for _, c := range catalog {
		if c.kind != StudySections || unstudied >= c.target {
			fit = append(fit, Task{Kind: c.kind, Target: c.target, XP: DailyTaskXP})
		}
	}
	h := fnv.New32a()
	h.Write([]byte(sessionID + day.Format(time.DateOnly)))
	for seed := int(h.Sum32() >> 1); len(fit) > TasksPerDay; {
		k := seed % len(fit)
		fit = append(fit[:k], fit[k+1:]...)
	}
	return fit
}

// Состояния сундука — Daily.chest.state.
const (
	ChestLocked = "locked"
	ChestReady  = "ready"
	ChestOpened = "opened"
)

// Daily — день пользователя: цель, задания и сундук.
type Daily struct {
	Goal        Goal
	XP, Minutes int
	Tasks       []Task
	ChestOpened bool
}

// Value — сделано в единицах цели.
func (d Daily) Value() int { return d.Goal.Done(d.XP, d.Minutes) }

// Percent — выполнение цели, не больше 100.
func (d Daily) Percent() int { return min(100, d.Value()*100/d.Goal.Value) }

// TasksDone — сколько заданий выполнено.
func (d Daily) TasksDone() int {
	n := 0
	for _, t := range d.Tasks {
		if t.Done() {
			n++
		}
	}
	return n
}

// Chest — состояние сундука: готов, когда выполнены все задания дня.
func (d Daily) Chest() string {
	switch {
	case d.ChestOpened:
		return ChestOpened
	case len(d.Tasks) > 0 && d.TasksDone() == len(d.Tasks):
		return ChestReady
	}
	return ChestLocked
}

// Store — хранение дня пользователя.
type Store interface {
	// Daily — состояние дня, на который приходится now. Задания выбираются при первом обращении и дальше не меняются.
	Daily(ctx context.Context, sessionID string, now time.Time) (Daily, error)
	// OpenChest открывает сундук дня, начисляет xp и выдаёт предмет из сундука (ChestCosmetic) одной операцией и
	// возвращает этот предмет, "" — ничего не выпало. Сундук не готов или уже открыт — ErrChestNotReady.
	OpenChest(ctx context.Context, sessionID string, now time.Time, xp int) (string, error)
	AwardsStore
	LeagueStore
}

// Service — сценарии мотивации: главная, достижения, косметика, уведомления и лига недели.
type Service struct {
	store       Store
	awards      AwardsStore
	leagueStore LeagueStore
	now         func() time.Time

	leagueMu sync.Mutex
	league   *leagueCache
}

// Option — настройка сервиса.
type Option func(*Service)

// WithClock подменяет часы (для тестов).
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

// New создаёт сервис.
func New(store Store, opts ...Option) *Service {
	s := &Service{store: store, awards: store, leagueStore: store, now: time.Now}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Daily — цель, задания и сундук на сегодня.
func (s *Service) Daily(ctx context.Context, sessionID string) (Daily, error) {
	return s.store.Daily(ctx, sessionID, s.now())
}

// OpenChest открывает сегодняшний сундук и возвращает XP и предмет из него.
func (s *Service) OpenChest(ctx context.Context, sessionID string) (ChestReward, error) {
	id, err := s.store.OpenChest(ctx, sessionID, s.now(), ChestXP)
	if err != nil {
		return ChestReward{}, err
	}
	return ChestReward{XP: ChestXP, CosmeticID: id}, nil
}

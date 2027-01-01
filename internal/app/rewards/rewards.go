// Package rewards — геймификация (B-09): XP и уровни, серия дней, цель дня, задания дня и сундук. Здесь правила без
// ввода-вывода (Apply); начисляет XP хранилище — в той же транзакции, что и само событие (отметка раздела, итог теста
// или пробного КТ), поэтому награда не теряется и не выдаётся дважды.
package rewards

import (
	"errors"
	"time"
)

// Сколько XP за что.
const (
	SectionXP   = 10  // первая отметка «Изучено» у раздела
	CorrectXP   = 5   // первый верный ответ на вопрос в тесте
	FullTestXP  = 5   // в тесте отвечены все вопросы и есть хотя бы один первый верный ответ
	KTPointXP   = 2   // балл пробного КТ
	KTPassedXP  = 100 // пробный КТ сдан
	DailyTaskXP = 20  // задание дня
	ChestXP     = 50  // сундук дня
)

// levelStep — шаг уровней: следующий уровень на 2*levelStep XP дороже предыдущего.
const levelStep = 25

const (
	// answerTime — больше времени на один отвеченный вопрос в минуты занятий не идёт: вкладку с тестом могли
	// оставить открытой на ночь. В пробном КТ на задание отведено примерно столько же.
	answerTime = 2 * time.Minute
	// Минуты за раздел оцениваются по длине текста: сколько его читали, сервер не знает.
	readRunesPerMinute = 1000
	maxReadMinutes     = 15
)

// ErrChestNotReady — сундук открыть нельзя: не все задания дня выполнены или он уже открыт.
var ErrChestNotReady = errors.New("сундук закрыт или уже открыт")

// levelStart — с какого XP начинается уровень: 0, 50, 150, 300, 500…
func levelStart(level int) int { return levelStep * level * (level - 1) }

// Level — уровень по сумме XP, от 1.
func Level(xp int) int {
	level := 1
	for levelStart(level+1) <= xp {
		level++
	}
	return level
}

// XPToNext — сколько XP осталось до следующего уровня.
func XPToNext(xp int) int { return levelStart(Level(xp)+1) - xp }

// zone — время Казахстана. С 1 марта 2024 года вся страна живёт по UTC+5 без перевода часов; смещение задано числом,
// потому что в образе distroless базы поясов может не быть, а в старой у Алматы ещё UTC+6.
var zone = time.FixedZone("UTC+5", 5*60*60)

// Day — день занятий, в который попадает момент t, по времени Казахстана. Дата — полночь UTC, как у типа date в базе.
func Day(t time.Time) time.Time {
	y, m, d := t.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// CurrentStreak — серия на день today: пока вчерашний день засчитан, серия жива, иначе она прервалась. lastActive — последний
// засчитанный день, нулевое время — такого не было.
func CurrentStreak(days int, lastActive, today time.Time) int {
	if lastActive.Before(today.AddDate(0, 0, -1)) {
		return 0
	}
	return days
}

// Единицы цели дня — DailyGoalSetting.type.
const (
	GoalMinutes = "minutes"
	GoalXP      = "xp"
)

// Goal — цель дня.
type Goal struct {
	Type  string
	Value int
}

// Valid — цель в границах контракта.
func (g Goal) Valid() bool {
	return (g.Type == GoalMinutes || g.Type == GoalXP) && g.Value >= 5 && g.Value <= 600
}

// Done — сколько сделано за день в единицах цели.
func (g Goal) Done(xp, minutes int) int {
	if g.Type == GoalXP {
		return xp
	}
	return minutes
}

// Event — за что начислить: XP, минуты занятий и вклад в задания дня. День берётся по At.
type Event struct {
	At          time.Time
	XP, Minutes int
	Tasks       map[string]int // вид задания → на сколько продвинулось
}

// SectionStudied — раздел отмечен изученным впервые; runes — длина его текста в символах.
func SectionStudied(at time.Time, runes int) Event {
	minutes := min(max((runes+readRunesPerMinute-1)/readRunesPerMinute, 1), maxReadMinutes)
	return Event{At: at, XP: SectionXP, Minutes: minutes, Tasks: map[string]int{StudySections: 1}}
}

// TestFinished — завершён тест из total вопросов, начатый в started. firstCorrect — сколько из верных ответов стали
// первыми верными на свой вопрос: XP даётся только за них, иначе один и тот же тест можно было бы проходить заново
// без конца. Задания дня считают все ответы. За тест без единого ответа не даётся ничего.
func TestFinished(started, finished time.Time, answered, correct, firstCorrect, total int) Event {
	e := answers(started, finished, answered, correct)
	e.XP = CorrectXP * firstCorrect
	if answered > 0 {
		e.Tasks[FinishTests] = 1
		if answered == total && firstCorrect > 0 {
			e.XP += FullTestXP
		}
	}
	return e
}

// KTFinished — завершён пробный КТ: answered — заданий с ответом, correct — с полным баллом.
func KTFinished(started, finished time.Time, answered, correct, points int, passed bool) Event {
	e := answers(started, finished, answered, correct)
	e.XP = KTPointXP * points
	if passed {
		e.XP += KTPassedXP
	}
	return e
}

func answers(started, finished time.Time, answered, correct int) Event {
	spent := min(max(finished.Sub(started), 0), time.Duration(answered)*answerTime)
	return Event{At: finished, Minutes: int(spent.Round(time.Minute) / time.Minute),
		Tasks: map[string]int{SolveQuestions: answered, CorrectAnswers: correct}}
}

// State — всё, что меняет начисление: счётчики пользователя и один день — тот, на который пришлось событие.
type State struct {
	XP         int
	Streak     int
	BestStreak int
	LastActive time.Time // последний день, засчитанный в серию; нулевое время — такого не было

	Goal              Goal
	Day               time.Time
	DayXP, DayMinutes int
	Tasks             []Task
}

// Apply начисляет событие и возвращает новое состояние; s не меняется. Задание, выполненное этим событием, сразу
// приносит свой XP. День идёт в серию, когда выполнена цель дня.
func Apply(s State, e Event) State {
	gained := e.XP
	tasks := make([]Task, len(s.Tasks))
	for i, t := range s.Tasks {
		if !t.Done() {
			t.Progress = min(t.Progress+e.Tasks[t.Kind], t.Target)
			if t.Done() {
				gained += t.XP
			}
		}
		tasks[i] = t
	}
	s.Tasks = tasks
	s.XP += gained
	s.DayXP += gained
	s.DayMinutes += e.Minutes
	// Событие может прийтись и на прошедший день: просроченный пробный КТ закрывается следующим запросом, а время
	// завершения — его срок. Если позже этого дня серия уже продолжилась, задним числом она не пересчитывается.
	if s.Goal.Done(s.DayXP, s.DayMinutes) >= s.Goal.Value && s.Day.After(s.LastActive) {
		s.Streak = CurrentStreak(s.Streak, s.LastActive, s.Day) + 1
		s.BestStreak = max(s.BestStreak, s.Streak)
		s.LastActive = s.Day
	}
	return s
}

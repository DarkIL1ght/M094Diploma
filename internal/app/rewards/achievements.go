package rewards

// Достижения (B-10). Каталог — в коде: в базе только коды и полученные уровни (achievements), поэтому новое
// достижение не требует миграции. Уровень считается по накопленной статистике Stats, а не по отдельным событиям:
// пересчёт после каждого события не пропустит уровень, даже если статистика выросла сразу на несколько шагов.

// Stats — то, из чего считаются достижения.
type Stats struct {
	BestStreak   int // лучшая серия дней
	Tests        int // завершённых тестов, где был хотя бы один ответ
	PerfectTests int // тестов из 5 и больше вопросов без единой ошибки
	NightTests   int // тестов, завершённых с 00:00 до 05:00 по времени Казахстана
	Sections     int // разделов, которые хоть раз отмечали изученными: снятая отметка тоже считается, как и для XP
	Correct      int // верных ответов за всё время, в тестах и КТ
	KTs          int // завершённых попыток пробного КТ, и просроченных тоже
	KTPassed     int // сданных попыток пробного КТ
	Level        int // уровень пользователя
}

// MaxAchievementLevel — у достижения уровни I–V.
const MaxAchievementLevel = 5

// Achievement — достижение каталога. Targets — сколько нужно для уровней I–V, по возрастанию.
type Achievement struct {
	ID, Title, Description string
	Hidden                 bool // показывается силуэтом «???», пока не получено
	Targets                [MaxAchievementLevel]int
	value                  func(Stats) int
}

// Achievements — каталог в порядке показа.
var Achievements = []Achievement{
	{ID: "streak", Title: "Серия", Description: "Занимайтесь несколько дней подряд",
		Targets: [5]int{3, 7, 14, 30, 60}, value: func(s Stats) int { return s.BestStreak }},
	{ID: "tests", Title: "Тесты", Description: "Завершайте тесты по темам и практике",
		Targets: [5]int{1, 5, 20, 50, 100}, value: func(s Stats) int { return s.Tests }},
	{ID: "sections", Title: "Учёба", Description: "Отмечайте разделы изученными",
		Targets: [5]int{1, 10, 25, 50, 100}, value: func(s Stats) int { return s.Sections }},
	{ID: "correct", Title: "Верные ответы", Description: "Отвечайте верно в тестах и пробном КТ",
		Targets: [5]int{10, 50, 200, 500, 1000}, value: func(s Stats) int { return s.Correct }},
	{ID: "kt", Title: "Пробный КТ", Description: "Проходите пробный КТ до конца",
		Targets: [5]int{1, 3, 5, 10, 20}, value: func(s Stats) int { return s.KTs }},
	{ID: "kt_passed", Title: "Порог пройден", Description: "Сдавайте пробный КТ",
		Targets: [5]int{1, 2, 3, 5, 10}, value: func(s Stats) int { return s.KTPassed }},
	{ID: "level", Title: "Уровень", Description: "Поднимайте уровень",
		Targets: [5]int{3, 5, 10, 15, 20}, value: func(s Stats) int { return s.Level }},
	{ID: "perfect", Title: "Без ошибок", Description: "Тест из 5 и больше вопросов без единой ошибки", Hidden: true,
		Targets: [5]int{1, 3, 10, 25, 50}, value: func(s Stats) int { return s.PerfectTests }},
	{ID: "night_owl", Title: "Сова", Description: "Завершите тест между полуночью и пятью утра", Hidden: true,
		Targets: [5]int{1, 5, 10, 25, 50}, value: func(s Stats) int { return s.NightTests }},
}

// AchievementByID — достижение каталога; ok = false — такого нет (убрали из каталога).
func AchievementByID(id string) (Achievement, bool) {
	for _, a := range Achievements {
		if a.ID == id {
			return a, true
		}
	}
	return Achievement{}, false
}

// Value — текущее значение статистики для достижения.
func (a Achievement) Value(s Stats) int { return a.value(s) }

// LevelFor — уровень достижения при значении v: 0 — не получено.
func (a Achievement) LevelFor(v int) int {
	level := 0
	for level < MaxAchievementLevel && v >= a.Targets[level] {
		level++
	}
	return level
}

// Progress — прогресс до следующего уровня; у полученного целиком — до последнего.
func (a Achievement) Progress(v int) (current, target int) {
	level := min(a.LevelFor(v), MaxAchievementLevel-1)
	return v, a.Targets[level]
}

// Unlock — достижение получено или поднялось до уровня Level.
type Unlock struct {
	ID    string
	Level int
}

// Title — название достижения для Unlock.
func (u Unlock) Title() string {
	a, _ := AchievementByID(u.ID)
	return a.Title
}

// Unlocks — какие достижения получены или поднялись при статистике s; have — полученные уровни. Уровень не понижается:
// статистика может и уменьшиться (раздел сняли с «Изучено»), а полученное остаётся.
func Unlocks(have map[string]int, s Stats) []Unlock {
	var out []Unlock
	for _, a := range Achievements {
		if level := a.LevelFor(a.value(s)); level > have[a.ID] {
			out = append(out, Unlock{ID: a.ID, Level: level})
		}
	}
	return out
}

package rewards

import (
	"fmt"
	"strings"
)

// Виды косметики — Cosmetic.type в контракте.
const (
	CosmeticAccent  = "accent"
	CosmeticPattern = "pattern"
	CosmeticFrame   = "frame"
)

// Чем открывается косметика.
const (
	unlockFree        = iota // открыта всем с самого начала
	unlockLevel              // уровнем пользователя
	unlockAchievement        // уровнем достижения
	unlockChest              // выпадает из сундука дня
)

// Cosmetic — предмет каталога. Level — нужный уровень: пользователя (unlockLevel) или достижения Achievement
// (unlockAchievement).
type Cosmetic struct {
	ID, Title   string
	how         int
	Level       int
	Achievement string
}

// Type — вид предмета по префиксу кода: accent-…, pattern-…, frame-….
func (c Cosmetic) Type() string { return c.ID[:strings.IndexByte(c.ID, '-')] }

// Free — открыт всем с самого начала.
func (c Cosmetic) Free() bool { return c.how == unlockFree }

// Hint — чем открывается, для закрытого предмета.
func (c Cosmetic) Hint() string {
	switch c.how {
	case unlockLevel:
		return fmt.Sprintf("Уровень %d", c.Level)
	case unlockAchievement:
		a, _ := AchievementByID(c.Achievement)
		if a.Hidden {
			return "Скрытое достижение"
		}
		return fmt.Sprintf("Достижение «%s» %s", a.Title, Roman(c.Level))
	case unlockChest:
		return "Сундук дня"
	}
	return ""
}

// Cosmetics — каталог в порядке показа. Акценты совпадают с web/index.html (#accent-options), узоры — с фонами
// web/styles.css: pattern-1 — без узора, дальше dots, ruled, brackets.
var Cosmetics = []Cosmetic{
	{ID: "accent-1", Title: "Красный", how: unlockFree},
	{ID: "accent-2", Title: "Оранжевый", how: unlockLevel, Level: 3},
	{ID: "accent-3", Title: "Янтарный", how: unlockLevel, Level: 10},
	{ID: "accent-4", Title: "Зелёный", how: unlockLevel, Level: 5},
	{ID: "accent-5", Title: "Бирюзовый", how: unlockAchievement, Achievement: "streak", Level: 2},
	{ID: "accent-6", Title: "Синий", how: unlockChest},
	{ID: "accent-7", Title: "Фиолетовый", how: unlockLevel, Level: 15},
	{ID: "accent-8", Title: "Розовый", how: unlockChest},
	{ID: "pattern-1", Title: "Без узора", how: unlockFree},
	{ID: "pattern-2", Title: "Точки", how: unlockAchievement, Achievement: "sections", Level: 1},
	{ID: "pattern-3", Title: "Линейка", how: unlockChest},
	{ID: "pattern-4", Title: "Скобки", how: unlockAchievement, Achievement: "night_owl", Level: 1},
	{ID: "frame-bronze", Title: "Бронзовая рамка", how: unlockAchievement, Achievement: "tests", Level: 2},
	{ID: "frame-silver", Title: "Серебряная рамка", how: unlockAchievement, Achievement: "kt_passed", Level: 1},
	{ID: "frame-gold", Title: "Золотая рамка", how: unlockLevel, Level: 20},
}

// CosmeticByID — предмет каталога; ok = false — такого нет.
func CosmeticByID(id string) (Cosmetic, bool) {
	for _, c := range Cosmetics {
		if c.ID == id {
			return c, true
		}
	}
	return Cosmetic{}, false
}

// Earned — предметы, которые открываются уровнем level и полученными достижениями: их выдаёт сервер сам. Бесплатные и
// из сундука сюда не входят.
func Earned(level int, achievements map[string]int) []string {
	var ids []string
	for _, c := range Cosmetics {
		if c.how == unlockLevel && level >= c.Level || c.how == unlockAchievement && achievements[c.Achievement] >= c.Level {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

// ChestCosmetic — что выпадает из сундука: первый по каталогу предмет из сундука, которого у пользователя ещё нет.
// "" — все уже выпали, в сундуке только XP.
func ChestCosmetic(unlocked func(id string) bool) string {
	for _, c := range Cosmetics {
		if c.how == unlockChest && !unlocked(c.ID) {
			return c.ID
		}
	}
	return ""
}

// Roman — уровень достижения римской цифрой: I–V.
func Roman(level int) string {
	if level < 1 || level > MaxAchievementLevel {
		return ""
	}
	return [...]string{"I", "II", "III", "IV", "V"}[level-1]
}

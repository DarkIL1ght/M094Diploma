package rewards_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// Каталоги собраны правильно: коды уникальны, уровни растут, косметика ссылается на существующие достижения.
func TestCatalogs(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range rewards.Achievements {
		if seen[a.ID] || a.Title == "" || a.Description == "" {
			t.Errorf("достижение %q: повтор или пустые поля", a.ID)
		}
		seen[a.ID] = true
		for i := 1; i < len(a.Targets); i++ {
			if a.Targets[i] <= a.Targets[i-1] || a.Targets[0] < 1 {
				t.Errorf("достижение %q: уровни не растут: %v", a.ID, a.Targets)
			}
		}
	}
	free := map[string]int{}
	for _, c := range rewards.Cosmetics {
		if _, ok := rewards.CosmeticByID(c.ID); !ok || c.Title == "" || c.Hint() == "" && !c.Free() {
			t.Errorf("косметика %q: пустые поля", c.ID)
		}
		if !slices.Contains([]string{rewards.CosmeticAccent, rewards.CosmeticPattern, rewards.CosmeticFrame}, c.Type()) {
			t.Errorf("косметика %q: вид %q", c.ID, c.Type())
		}
		if c.Achievement != "" {
			a, ok := rewards.AchievementByID(c.Achievement)
			if !ok || c.Level < 1 || c.Level > rewards.MaxAchievementLevel {
				t.Errorf("косметика %q: нет достижения %q уровня %d", c.ID, c.Achievement, c.Level)
			}
			if a.Hidden && strings.Contains(c.Hint(), a.Title) {
				t.Errorf("косметика %q: подсказка выдаёт скрытое достижение", c.ID)
			}
		}
		if c.Free() {
			free[c.Type()]++
		}
	}
	// по умолчанию надеты accent-1 и pattern-1 (profile.Default), рамки нет
	if free[rewards.CosmeticAccent] != 1 || free[rewards.CosmeticPattern] != 1 || free[rewards.CosmeticFrame] != 0 {
		t.Errorf("бесплатных: %v", free)
	}
}

func TestAchievementLevels(t *testing.T) {
	a, _ := rewards.AchievementByID("streak") // 3, 7, 14, 30, 60
	for _, c := range []struct{ v, level, current, target int }{
		{0, 0, 0, 3}, {2, 0, 2, 3}, {3, 1, 3, 7}, {13, 2, 13, 14}, {60, 5, 60, 60}, {100, 5, 100, 60},
	} {
		cur, target := a.Progress(c.v)
		if got := a.LevelFor(c.v); got != c.level || cur != c.current || target != c.target {
			t.Errorf("серия %d: уровень %d, прогресс %d/%d", c.v, got, cur, target)
		}
	}
}

func TestUnlocks(t *testing.T) {
	s := rewards.Stats{BestStreak: 8, Tests: 1, Level: 1}
	got := rewards.Unlocks(nil, s)
	want := []rewards.Unlock{{ID: "streak", Level: 2}, {ID: "tests", Level: 1}} // сразу II, пропущенный I не нужен
	if !slices.Equal(got, want) {
		t.Fatalf("новые: %v", got)
	}
	if got := rewards.Unlocks(map[string]int{"streak": 2, "tests": 1}, s); got != nil {
		t.Fatalf("повторно: %v", got)
	}
	// статистика уменьшилась (раздел сняли с «Изучено») — полученный уровень остаётся
	if got := rewards.Unlocks(map[string]int{"sections": 3}, rewards.Stats{Sections: 1}); got != nil {
		t.Fatalf("уровень понизился: %v", got)
	}
	if u := (rewards.Unlock{ID: "perfect", Level: 1}); u.Title() != "Без ошибок" {
		t.Fatalf("название: %q", u.Title())
	}
}

func TestEarnedAndChest(t *testing.T) {
	if got := rewards.Earned(1, nil); got != nil {
		t.Fatalf("новичку: %v", got)
	}
	got := rewards.Earned(10, map[string]int{"streak": 2, "tests": 1})
	if want := []string{"accent-2", "accent-3", "accent-4", "accent-5"}; !slices.Equal(got, want) {
		t.Fatalf("уровень 10 и серия II: %v", got)
	}
	have := map[string]bool{}
	var drops []string
	for range 4 {
		id := rewards.ChestCosmetic(func(id string) bool { return have[id] })
		have[id] = true
		drops = append(drops, id)
	}
	if want := []string{"accent-6", "accent-8", "pattern-3", ""}; !slices.Equal(drops, want) {
		t.Fatalf("из сундуков: %q", drops)
	}
	if c, _ := rewards.CosmeticByID("accent-3"); c.Hint() != "Уровень 10" {
		t.Fatalf("подсказка: %q", c.Hint())
	}
	if c, _ := rewards.CosmeticByID("accent-5"); c.Hint() != "Достижение «Серия» II" {
		t.Fatalf("подсказка: %q", c.Hint())
	}
}

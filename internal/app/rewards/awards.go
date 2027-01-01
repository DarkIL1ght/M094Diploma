package rewards

import (
	"context"
	"time"
)

// Виды уведомлений — Notification.type; показываются тостами (O2) и окном достижения (O3).
const (
	NoteXP               = "xp"
	NoteLevelUp          = "level_up"
	NoteAchievement      = "achievement"
	NoteChestReady       = "chest_ready"
	NoteCosmeticUnlocked = "cosmetic_unlocked"
)

// Notification — награда, ещё не показанная пользователю. XP — для xp и level_up, Level — новый уровень для level_up,
// Achievement — для achievement, CosmeticID — для cosmetic_unlocked.
type Notification struct {
	ID          string
	Type        string
	CreatedAt   time.Time
	XP, Level   int
	Achievement Unlock
	CosmeticID  string
}

// MaxSeenIDs — сколько уведомлений можно отметить показанными за один запрос.
const MaxSeenIDs = 100

// AchievementLevel — полученный уровень достижения и когда он получен.
type AchievementLevel struct {
	Level int
	At    time.Time
}

// AchievementState — достижение пользователя для GET /api/achievements.
type AchievementState struct {
	Achievement
	Level      int // 0 — не получено
	Value      int // текущее значение статистики
	UnlockedAt *time.Time
}

// Secret — скрытое и ещё не полученное: название, описание и прогресс не показываются.
func (a AchievementState) Secret() bool { return a.Hidden && a.Level == 0 }

// CosmeticState — предмет каталога у пользователя для GET /api/cosmetics.
type CosmeticState struct {
	Cosmetic
	Unlocked, Selected bool
}

// Selection — надетая косметика; Frame "" — без рамки.
type Selection struct{ Accent, Pattern, Frame string }

// ChestReward — что выпало из сундука; CosmeticID "" — только XP.
type ChestReward struct {
	XP         int
	CosmeticID string
}

// AwardsStore — хранение достижений, косметики и уведомлений.
type AwardsStore interface {
	// Achievements — статистика и полученные уровни.
	Achievements(ctx context.Context, sessionID string) (Stats, map[string]AchievementLevel, error)
	// Cosmetics — открытые предметы (выданные сервером; бесплатные сюда не входят) и надетые.
	Cosmetics(ctx context.Context, sessionID string) (map[string]bool, Selection, error)
	// Notifications — непоказанные уведомления по порядку появления. Пока идёт пробный КТ, они копятся и не отдаются.
	Notifications(ctx context.Context, sessionID string, now time.Time) ([]Notification, error)
	// MarkSeen отмечает уведомления показанными; чужие, неизвестные и уже показанные пропускаются.
	MarkSeen(ctx context.Context, sessionID string, ids []string, now time.Time) error
}

// Achievements — все достижения каталога с уровнем и прогрессом пользователя.
func (s *Service) Achievements(ctx context.Context, sessionID string) ([]AchievementState, error) {
	stats, have, err := s.awards.Achievements(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([]AchievementState, len(Achievements))
	for i, a := range Achievements {
		out[i] = AchievementState{Achievement: a, Level: have[a.ID].Level, Value: a.Value(stats)}
		if out[i].Level > 0 {
			at := have[a.ID].At
			out[i].UnlockedAt = &at
		}
	}
	return out, nil
}

// Cosmetics — весь каталог косметики: открыто ли и надето ли.
func (s *Service) Cosmetics(ctx context.Context, sessionID string) ([]CosmeticState, error) {
	unlocked, sel, err := s.awards.Cosmetics(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([]CosmeticState, len(Cosmetics))
	for i, c := range Cosmetics {
		var selected bool
		switch c.Type() {
		case CosmeticAccent:
			selected = c.ID == sel.Accent
		case CosmeticPattern:
			selected = c.ID == sel.Pattern
		case CosmeticFrame:
			selected = c.ID == sel.Frame
		}
		out[i] = CosmeticState{Cosmetic: c, Unlocked: c.Free() || unlocked[c.ID], Selected: selected}
	}
	return out, nil
}

// Notifications — непоказанные уведомления.
func (s *Service) Notifications(ctx context.Context, sessionID string) ([]Notification, error) {
	return s.awards.Notifications(ctx, sessionID, s.now())
}

// MarkSeen отмечает уведомления показанными; ids не больше MaxSeenIDs (проверяет HTTP-слой).
func (s *Service) MarkSeen(ctx context.Context, sessionID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.awards.MarkSeen(ctx, sessionID, ids, s.now())
}

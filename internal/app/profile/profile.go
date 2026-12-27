// Package profile — профиль для GET /api/me (XP и серия из геймификации, B-09) и настройки пользователя, в том числе
// цель дня.
package profile

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// ErrLocked — выбранная косметика ещё не открыта.
var ErrLocked = errors.New("косметика не открыта")

// InvalidError — настройки не прошли проверку; Message показывается пользователю (400 bad_request).
type InvalidError struct{ Message string }

func (e *InvalidError) Error() string { return e.Message }

// Settings — настройки. ExamDate nil — дата КТ не задана, AvatarFrame nil — без рамки.
type Settings struct {
	Theme, Accent, Pattern string
	AvatarFrame            *string
	FocusMode              bool
	ExamDate               *time.Time
	Goal                   rewards.Goal
}

// Косметика, открытая с самого начала.
const (
	defaultAccent  = "accent-1"
	defaultPattern = "pattern-1"
)

// Profile — профиль. Streak — серия на сегодня: прерванная — 0.
type Profile struct {
	Onboarded          bool
	XP                 int
	Streak, BestStreak int
	Settings           Settings
}

// Default — профиль нового пользователя; то же самое — значения по умолчанию в таблице sessions.
func Default() Profile {
	return Profile{Settings: Settings{Theme: "system", Accent: defaultAccent, Pattern: defaultPattern,
		Goal: rewards.Goal{Type: rewards.GoalMinutes, Value: 30}}}
}

// Patch — что изменить; nil — не менять. ExamDate и AvatarFrame: указатель на nil стирает значение.
type Patch struct {
	Theme, Accent, Pattern *string
	AvatarFrame            **string
	FocusMode, Onboarded   *bool
	ExamDate               **time.Time
	Goal                   *rewards.Goal
}

// Apply меняет настройки по p.
func (p Patch) Apply(s *Settings) {
	set(&s.Theme, p.Theme)
	set(&s.Accent, p.Accent)
	set(&s.Pattern, p.Pattern)
	set(&s.AvatarFrame, p.AvatarFrame)
	set(&s.FocusMode, p.FocusMode)
	set(&s.ExamDate, p.ExamDate)
	set(&s.Goal, p.Goal)
}

func set[T any](dst, v *T) {
	if v != nil {
		*dst = *v
	}
}

// Cosmetics — какая косметика из p должна быть открыта: новая для пользователя и не выданная с самого начала.
func (p Patch) Cosmetics(current Settings) []string {
	var ids []string
	need := func(id *string, now, free string) {
		if id != nil && *id != now && *id != free {
			ids = append(ids, *id)
		}
	}
	need(p.Accent, current.Accent, defaultAccent)
	need(p.Pattern, current.Pattern, defaultPattern)
	if p.AvatarFrame != nil {
		now := ""
		if current.AvatarFrame != nil {
			now = *current.AvatarFrame
		}
		need(*p.AvatarFrame, now, "")
	}
	return ids
}

var themes = []string{"light", "dark", "system"}

// cosmeticRe — вид кода косметики. Префикс — её тип: рамку нельзя выбрать как акцент, даже открытую.
var cosmeticRe = regexp.MustCompile(`^(accent|pattern|frame)-[a-z0-9-]{1,40}$`)

func validCosmetic(kind string, id *string) bool {
	if id == nil {
		return true
	}
	m := cosmeticRe.FindStringSubmatch(*id)
	return m != nil && m[1] == kind
}

func (p Patch) validate() error {
	var frame *string
	if p.AvatarFrame != nil {
		frame = *p.AvatarFrame
	}
	switch {
	case p.Theme != nil && !slices.Contains(themes, *p.Theme):
		return &InvalidError{"theme — light, dark или system"}
	case !validCosmetic("accent", p.Accent):
		return &InvalidError{"Нет такого акцента"}
	case !validCosmetic("pattern", p.Pattern):
		return &InvalidError{"Нет такого узора"}
	case !validCosmetic("frame", frame):
		return &InvalidError{"Нет такой рамки"}
	case p.Goal != nil && !p.Goal.Valid():
		return &InvalidError{"daily_goal: type — minutes или xp, value — от 5 до 600"}
	}
	return nil
}

// Store — хранение профиля.
type Store interface {
	Profile(ctx context.Context, sessionID string, now time.Time) (Profile, error)
	// UpdateSettings меняет настройки и возвращает новые; косметика из Patch.Cosmetics закрыта — ErrLocked, и ничего не
	// меняется. Если новая цель дня уже выполнена, день сразу идёт в серию.
	UpdateSettings(ctx context.Context, sessionID string, p Patch, now time.Time) (Settings, error)
}

// Service — сценарии профиля.
type Service struct {
	store Store
	now   func() time.Time
}

// New создаёт сервис.
func New(store Store) *Service { return &Service{store: store, now: time.Now} }

// Get — профиль пользователя.
func (s *Service) Get(ctx context.Context, sessionID string) (Profile, error) {
	return s.store.Profile(ctx, sessionID, s.now())
}

// UpdateSettings проверяет и сохраняет настройки.
func (s *Service) UpdateSettings(ctx context.Context, sessionID string, p Patch) (Settings, error) {
	if err := p.validate(); err != nil {
		return Settings{}, err
	}
	return s.store.UpdateSettings(ctx, sessionID, p, s.now())
}

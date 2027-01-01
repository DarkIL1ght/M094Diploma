package profile_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func ptr[T any](v T) *T { return &v }

func TestPatchApply(t *testing.T) {
	exam := time.Date(2027, 7, 20, 0, 0, 0, 0, time.UTC)
	frame := "frame-gold"
	s := profile.Default().Settings
	s.AvatarFrame, s.ExamDate = &frame, &exam

	profile.Patch{}.Apply(&s) // пустой PATCH ничего не меняет
	if s.Theme != "system" || s.AvatarFrame == nil || s.ExamDate == nil {
		t.Fatalf("пустой PATCH изменил настройки: %+v", s)
	}

	var noFrame *string
	var noExam *time.Time
	profile.Patch{Theme: ptr("dark"), FocusMode: ptr(true), AvatarFrame: &noFrame, ExamDate: &noExam,
		Goal: &rewards.Goal{Type: rewards.GoalXP, Value: 50}}.Apply(&s)
	if s.Theme != "dark" || !s.FocusMode || s.AvatarFrame != nil || s.ExamDate != nil ||
		s.Goal != (rewards.Goal{Type: rewards.GoalXP, Value: 50}) || s.Accent != "accent-1" {
		t.Fatalf("после PATCH: %+v", s)
	}
}

func TestPatchCosmetics(t *testing.T) {
	cur := profile.Default().Settings
	cur.Accent = "accent-3"
	var noFrame *string
	for _, c := range []struct {
		name  string
		patch profile.Patch
		want  []string
	}{
		{"ничего не выбрано", profile.Patch{Theme: ptr("dark")}, nil},
		{"открытые всем", profile.Patch{Accent: ptr("accent-1"), Pattern: ptr("pattern-1")}, nil},
		{"уже надетый акцент", profile.Patch{Accent: ptr("accent-3")}, nil},
		{"снять рамку", profile.Patch{AvatarFrame: &noFrame}, nil},
		{"новый акцент и рамка", profile.Patch{Accent: ptr("accent-5"), AvatarFrame: ptr(ptr("frame-gold"))},
			[]string{"accent-5", "frame-gold"}},
		{"новый узор", profile.Patch{Pattern: ptr("pattern-2")}, []string{"pattern-2"}},
	} {
		if got := c.patch.Cosmetics(cur); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, ожидалось %v", c.name, got, c.want)
		}
	}
}

// store — profile.Store в памяти: открыта только косметика из open.
type store struct {
	s     profile.Settings
	open  []string
	calls int
}

func (st *store) Profile(context.Context, string, time.Time) (profile.Profile, error) {
	return profile.Profile{Settings: st.s}, nil
}

func (st *store) UpdateSettings(_ context.Context, _ string, p profile.Patch, _ time.Time) (profile.Settings, error) {
	st.calls++
	for _, id := range p.Cosmetics(st.s) {
		if !slices.Contains(st.open, id) {
			return profile.Settings{}, profile.ErrLocked
		}
	}
	p.Apply(&st.s)
	return st.s, nil
}

func TestUpdateSettingsValidation(t *testing.T) {
	for _, c := range []struct {
		name  string
		patch profile.Patch
		ok    bool
	}{
		{"тема", profile.Patch{Theme: ptr("light")}, true},
		{"нет такой темы", profile.Patch{Theme: ptr("neon")}, false},
		{"акцент", profile.Patch{Accent: ptr("accent-2")}, true},
		{"рамка вместо акцента", profile.Patch{Accent: ptr("frame-gold")}, false},
		{"узор с лишними символами", profile.Patch{Pattern: ptr("pattern-1; drop")}, false},
		{"рамка", profile.Patch{AvatarFrame: ptr(ptr("frame-gold"))}, true},
		{"акцент вместо рамки", profile.Patch{AvatarFrame: ptr(ptr("accent-2"))}, false},
		{"цель в минутах", profile.Patch{Goal: &rewards.Goal{Type: rewards.GoalMinutes, Value: 5}}, true},
		{"цель меньше 5", profile.Patch{Goal: &rewards.Goal{Type: rewards.GoalMinutes, Value: 4}}, false},
		{"цель больше 600", profile.Patch{Goal: &rewards.Goal{Type: rewards.GoalXP, Value: 601}}, false},
		{"нет в каталоге", profile.Patch{Accent: ptr("accent-99")}, false},
		{"неизвестная единица цели", profile.Patch{Goal: &rewards.Goal{Type: "hours", Value: 30}}, false},
	} {
		st := &store{s: profile.Default().Settings, open: []string{"accent-2", "frame-gold"}}
		_, err := profile.New(st).UpdateSettings(context.Background(), "me", c.patch)
		var invalid *profile.InvalidError
		if c.ok && err != nil || !c.ok && !errors.As(err, &invalid) {
			t.Errorf("%s: %v", c.name, err)
		}
		if !c.ok && st.calls != 0 {
			t.Errorf("%s: неверный PATCH дошёл до хранилища", c.name)
		}
	}
}

func TestUpdateSettingsLockedCosmetic(t *testing.T) {
	st := &store{s: profile.Default().Settings, open: []string{"accent-2"}}
	svc := profile.New(st)
	if _, err := svc.UpdateSettings(context.Background(), "me", profile.Patch{Accent: ptr("accent-3")}); !errors.Is(err, profile.ErrLocked) {
		t.Fatalf("закрытый акцент: %v", err)
	}
	if st.s.Accent != "accent-1" {
		t.Fatalf("закрытый акцент надет: %+v", st.s)
	}
	if s, err := svc.UpdateSettings(context.Background(), "me", profile.Patch{Accent: ptr("accent-2")}); err != nil || s.Accent != "accent-2" {
		t.Fatalf("открытый акцент: %+v, %v", s, err)
	}
}

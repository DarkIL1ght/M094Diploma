package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/memstore"
	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
)

// rewardsFake — профиль и день одного пользователя в памяти. Правила начисления проверяют тесты rewards и postgres.
type rewardsFake struct {
	profile  profile.Profile
	daily    rewards.Daily
	err      error
	stats    rewards.Stats
	levels   map[string]rewards.AchievementLevel
	unlocked map[string]bool
	notes    []rewards.Notification
	seen     []string
	league   []rewards.LeagueRow
}

func (f *rewardsFake) Profile(context.Context, string, time.Time) (profile.Profile, error) {
	return f.profile, f.err
}

func (f *rewardsFake) UpdateSettings(_ context.Context, _ string, p profile.Patch, _ time.Time) (profile.Settings, error) {
	if f.err == nil && len(p.Cosmetics(f.profile.Settings)) > 0 {
		return profile.Settings{}, profile.ErrLocked
	}
	p.Apply(&f.profile.Settings)
	if p.Onboarded != nil {
		f.profile.Onboarded = *p.Onboarded
	}
	return f.profile.Settings, f.err
}

func (f *rewardsFake) Daily(context.Context, string, time.Time) (rewards.Daily, error) {
	return f.daily, f.err
}

func (f *rewardsFake) OpenChest(context.Context, string, time.Time, int) (string, error) {
	if f.err == nil && f.daily.Chest() != rewards.ChestReady {
		return "", rewards.ErrChestNotReady
	}
	f.daily.ChestOpened = true
	id := rewards.ChestCosmetic(func(id string) bool { return f.unlocked[id] })
	if f.err == nil && id != "" {
		if f.unlocked == nil {
			f.unlocked = map[string]bool{}
		}
		f.unlocked[id] = true
	}
	return id, f.err
}

func (f *rewardsFake) Achievements(context.Context, string) (rewards.Stats, map[string]rewards.AchievementLevel, error) {
	return f.stats, f.levels, f.err
}

func (f *rewardsFake) Cosmetics(context.Context, string) (map[string]bool, rewards.Selection, error) {
	st := f.profile.Settings
	sel := rewards.Selection{Accent: st.Accent, Pattern: st.Pattern}
	if st.AvatarFrame != nil {
		sel.Frame = *st.AvatarFrame
	}
	return f.unlocked, sel, f.err
}

func (f *rewardsFake) Notifications(context.Context, string, time.Time) ([]rewards.Notification, error) {
	return f.notes, f.err
}

func (f *rewardsFake) LeagueRows(context.Context, time.Time, string) ([]rewards.LeagueRow, error) {
	return f.league, f.err
}

func (f *rewardsFake) MarkSeen(_ context.Context, _ string, ids []string, _ time.Time) error {
	f.seen = append(f.seen, ids...)
	return f.err
}

func newRewardsServer(t *testing.T, f *rewardsFake) (string, *http.Client, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	srv := httptest.NewServer(NewRouter(testLogger(&logs), Deps{
		Sessions: session.New(memstore.New()), Profile: profile.New(f), Rewards: rewards.New(f)}))
	t.Cleanup(srv.Close)
	c := browser(t)
	if resp, _ := call(t, c, http.MethodGet, srv.URL+"/api/me", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("сессия: %d", resp.StatusCode)
	}
	return srv.URL, c, &logs
}

func TestMeShowsProgress(t *testing.T) {
	f := &rewardsFake{profile: profile.Default()}
	f.profile.XP, f.profile.Streak, f.profile.BestStreak = 1240, 5, 12
	url, c, _ := newRewardsServer(t, f)
	me := getJSON(t, c, http.MethodGet, url+"/api/me", "", http.StatusOK)
	hasKeys(t, "Me", me, "created", "onboarded", "display_name", "level", "xp", "xp_to_next", "streak_days", "best_streak", "settings")
	if me["level"] != 7.0 || me["xp"] != 1240.0 || me["xp_to_next"] != 160.0 || me["streak_days"] != 5.0 || me["best_streak"] != 12.0 || me["created"] != false {
		t.Fatalf("профиль: %v", me)
	}
	// перенос на другое устройство отдаёт тот же прогресс
	key := getJSON(t, c, http.MethodPost, url+"/api/session/recovery-key", "", http.StatusOK)["key"].(string)
	if v := getJSON(t, browser(t), http.MethodPost, url+"/api/session/restore", `{"key":"`+key+`"}`, http.StatusOK); v["xp"] != 1240.0 || v["level"] != 7.0 {
		t.Fatalf("после переноса: %v", v)
	}
}

func TestSettingsFollowContract(t *testing.T) {
	f := &rewardsFake{profile: profile.Default()}
	url, c, _ := newRewardsServer(t, f)
	url += "/api/me/settings"
	st := getJSON(t, c, http.MethodPatch, url, `{"theme":"dark","focus_mode":true,"exam_date":"2027-06-15","daily_goal":{"type":"xp","value":600},"onboarded":true}`, http.StatusOK)
	hasKeys(t, "Settings", st, "theme", "accent", "pattern", "avatar_frame", "focus_mode", "exam_date", "daily_goal")
	goal := hasKeys(t, "daily_goal", st["daily_goal"], "type", "value")
	if st["theme"] != "dark" || st["focus_mode"] != true || st["exam_date"] != "2027-06-15" || st["accent"] != "accent-1" || goal["type"] != "xp" || goal["value"] != 600.0 || !f.profile.Onboarded {
		t.Fatalf("настройки: %v", st)
	}
	// непереданное не меняется, null стирает дату
	if st = getJSON(t, c, http.MethodPatch, url, `{}`, http.StatusOK); st["exam_date"] != "2027-06-15" || st["theme"] != "dark" {
		t.Fatalf("пустое изменение: %v", st)
	}
	if st = getJSON(t, c, http.MethodPatch, url, `{"exam_date":null,"avatar_frame":null}`, http.StatusOK); st["exam_date"] != nil || st["focus_mode"] != true {
		t.Fatalf("дата не стёрлась: %v", st)
	}
	if v := getJSON(t, c, http.MethodPatch, url, `{"accent":"accent-3"}`, http.StatusConflict); v["code"] != "cosmetic_locked" {
		t.Fatalf("закрытый акцент: %v", v)
	}
	for _, body := range []string{
		`{"theme":"pink"}`, `{"theme":null}`, `{"theme":5}`, `{"focus_mode":null}`, `{"focus_mode":"да"}`, `{"unknown":1}`, `[]`, `{`,
		`{"exam_date":"15.06.2027"}`, `{"exam_date":"2027-02-30"}`, `{"exam_date":5}`,
		`{"daily_goal":{"type":"xp","value":4}}`, `{"daily_goal":{"type":"xp","value":601}}`, `{"daily_goal":{"type":"pages","value":10}}`,
		`{"daily_goal":{"value":10}}`, `{"daily_goal":null}`, `{"accent":""}`, `{"accent":"frame-gold"}`, `{"avatar_frame":"accent-1"}`, `{"pattern":"pattern-\u0000"}`,
	} {
		if v := getJSON(t, c, http.MethodPatch, url, body, http.StatusBadRequest); v["code"] != "bad_request" {
			t.Errorf("%s: %v", body, v)
		}
	}
	if f.profile.Settings.Theme != "dark" || f.profile.Settings.Goal.Value != 600 {
		t.Fatalf("неверный запрос изменил настройки: %+v", f.profile.Settings)
	}
}

func TestDailyFollowsContract(t *testing.T) {
	f := &rewardsFake{profile: profile.Default(), daily: rewards.Daily{Goal: rewards.Goal{Type: rewards.GoalMinutes, Value: 30}, Minutes: 18, XP: 90,
		Tasks: []rewards.Task{{Kind: rewards.SolveQuestions, Target: 10, Progress: 10, XP: 20}, {Kind: rewards.StudySections, Target: 2, Progress: 1, XP: 20}}}}
	url, c, _ := newRewardsServer(t, f)
	url += "/api/me/daily"
	d := getJSON(t, c, http.MethodGet, url, "", http.StatusOK)
	hasKeys(t, "Daily", d, "goal", "progress", "tasks", "chest")
	p := hasKeys(t, "progress", d["progress"], "value", "percent")
	chest := hasKeys(t, "chest", d["chest"], "state", "tasks_done", "tasks_total")
	tasks := items(t, d, "tasks")
	first, second := hasKeys(t, "task", tasks[0], "id", "title", "done", "xp"), hasKeys(t, "task", tasks[1], "id", "title", "done", "xp")
	if p["value"] != 18.0 || p["percent"] != 60.0 || chest["state"] != "locked" || chest["tasks_done"] != 1.0 || chest["tasks_total"] != 2.0 ||
		first["id"] != "dt-1" || first["title"] != "Решить 10 вопросов" || first["done"] != true || first["xp"] != 20.0 || second["done"] != false || second["title"] != "Изучить 2 раздела" {
		t.Fatalf("день: %v", d)
	}
	if v := getJSON(t, c, http.MethodPost, url+"/chest", "", http.StatusConflict); v["code"] != "chest_not_ready" {
		t.Fatalf("закрытый сундук: %v", v)
	}
	f.daily.Tasks[1].Progress = 2
	got := hasKeys(t, "ChestReward", getJSON(t, c, http.MethodPost, url+"/chest", "", http.StatusOK), "xp", "cosmetic_id")
	if got["xp"] != 50.0 || got["cosmetic_id"] != "accent-6" { // первый предмет из сундука по каталогу
		t.Fatalf("сундук: %v", got)
	}
	if v := getJSON(t, c, http.MethodPost, url+"/chest", "", http.StatusConflict); v["code"] != "chest_not_ready" {
		t.Fatalf("второй раз: %v", v)
	}
}

func TestRewardsRoutesErrors(t *testing.T) {
	f := &rewardsFake{profile: profile.Default()}
	url, c, logs := newRewardsServer(t, f)
	routes := []struct{ method, path, body string }{
		{http.MethodPatch, "/api/me/settings", `{"theme":"dark"}`}, {http.MethodGet, "/api/me/daily", ""}, {http.MethodPost, "/api/me/daily/chest", ""},
		{http.MethodGet, "/api/achievements", ""}, {http.MethodGet, "/api/cosmetics", ""}, {http.MethodGet, "/api/notifications", ""},
		{http.MethodPost, "/api/notifications/seen", `{"ids":["01900000-0000-7000-8000-000000000000"]}`}, {http.MethodGet, "/api/league", ""}}
	for _, r := range routes {
		if v := getJSON(t, browser(t), r.method, url+r.path, r.body, http.StatusUnauthorized); v["code"] != "no_session" {
			t.Errorf("%s без сессии: %v", r.path, v)
		}
	}
	f.err = errors.New("база недоступна")
	for _, r := range append(routes, struct{ method, path, body string }{http.MethodGet, "/api/me", ""}) {
		if v := getJSON(t, c, r.method, url+r.path, r.body, http.StatusInternalServerError); v["code"] != "internal" {
			t.Errorf("%s при сбое базы: %v", r.path, v)
		}
	}
	if n := strings.Count(logs.String(), "база недоступна"); n != len(routes)+1 {
		t.Errorf("ошибок в журнале %d", n)
	}
}

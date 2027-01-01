package httpapi

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func TestAchievementsFollowContract(t *testing.T) {
	f := &rewardsFake{profile: profile.Default(), stats: rewards.Stats{BestStreak: 5, Tests: 1},
		levels: map[string]rewards.AchievementLevel{"streak": {Level: 1, At: time.Date(2026, 11, 10, 20, 10, 0, 0, time.UTC)}}}
	url, c, _ := newRewardsServer(t, f)
	list := items(t, getJSON(t, c, http.MethodGet, url+"/api/achievements", "", http.StatusOK), "items")
	if len(list) != len(rewards.Achievements) {
		t.Fatalf("достижений %d", len(list))
	}
	byID := map[string]map[string]any{}
	for _, it := range list {
		a := hasKeys(t, "Achievement", it, "id", "hidden", "title", "description", "level", "max_level", "progress", "unlocked_at")
		byID[a["id"].(string)] = a
	}
	streak := byID["streak"]
	p := hasKeys(t, "progress", streak["progress"], "current", "target")
	if streak["hidden"] != false || streak["title"] != "Серия" || streak["level"] != 1.0 || streak["max_level"] != 5.0 ||
		p["current"] != 5.0 || p["target"] != 7.0 || streak["unlocked_at"] != "2026-11-10T20:10:00Z" {
		t.Fatalf("серия: %v", streak)
	}
	if tests := byID["tests"]; tests["level"] != 0.0 || tests["unlocked_at"] != nil { // статистика есть, но уровень ещё не выдан
		t.Fatalf("тесты: %v", tests)
	}
	// скрытое и не полученное — без названия, описания и прогресса
	perfect := byID["perfect"]
	if perfect["hidden"] != true || perfect["title"] != nil || perfect["description"] != nil ||
		hasKeys(t, "progress", perfect["progress"], "current", "target")["target"] != 1.0 {
		t.Fatalf("скрытое: %v", perfect)
	}
	f.levels["perfect"] = rewards.AchievementLevel{Level: 1, At: time.Now()}
	list = items(t, getJSON(t, c, http.MethodGet, url+"/api/achievements", "", http.StatusOK), "items")
	for _, it := range list {
		if a := it.(map[string]any); a["id"] == "perfect" && (a["hidden"] != false || a["title"] != "Без ошибок") {
			t.Fatalf("полученное скрытое: %v", a)
		}
	}
}

func TestCosmeticsFollowContract(t *testing.T) {
	frame := "frame-bronze"
	f := &rewardsFake{profile: profile.Default(), unlocked: map[string]bool{"frame-bronze": true}}
	f.profile.Settings.AvatarFrame = &frame
	url, c, _ := newRewardsServer(t, f)
	list := items(t, getJSON(t, c, http.MethodGet, url+"/api/cosmetics", "", http.StatusOK), "items")
	var selected []string
	byID := map[string]map[string]any{}
	for _, it := range list {
		x := hasKeys(t, "Cosmetic", it, "id", "type", "title", "unlocked", "selected", "unlock_hint")
		byID[x["id"].(string)] = x
		if x["selected"] == true {
			selected = append(selected, x["id"].(string))
		}
	}
	if len(list) != len(rewards.Cosmetics) || !slices.Equal(selected, []string{"accent-1", "pattern-1", "frame-bronze"}) {
		t.Fatalf("надеты: %v из %d", selected, len(list))
	}
	if a := byID["accent-1"]; a["type"] != "accent" || a["unlocked"] != true || a["unlock_hint"] != nil {
		t.Fatalf("бесплатный: %v", a)
	}
	if a := byID["accent-3"]; a["unlocked"] != false || a["unlock_hint"] != "Уровень 10" || a["title"] != "Янтарный" {
		t.Fatalf("закрытый: %v", a)
	}
	if a := byID["frame-bronze"]; a["type"] != "frame" || a["unlocked"] != true {
		t.Fatalf("открытая рамка: %v", a)
	}
}

func TestNotificationsFollowContract(t *testing.T) {
	at := time.Date(2026, 11, 17, 9, 30, 0, 0, time.UTC)
	f := &rewardsFake{profile: profile.Default(), notes: []rewards.Notification{
		{ID: "01900000-0000-7000-8000-000000000001", Type: rewards.NoteXP, CreatedAt: at, XP: 25},
		{ID: "01900000-0000-7000-8000-000000000002", Type: rewards.NoteLevelUp, CreatedAt: at, XP: 25, Level: 2},
		{ID: "01900000-0000-7000-8000-000000000003", Type: rewards.NoteAchievement, CreatedAt: at, Achievement: rewards.Unlock{ID: "streak", Level: 2}},
		{ID: "01900000-0000-7000-8000-000000000004", Type: rewards.NoteChestReady, CreatedAt: at},
		{ID: "01900000-0000-7000-8000-000000000005", Type: rewards.NoteCosmeticUnlocked, CreatedAt: at, CosmeticID: "accent-5"},
	}}
	url, c, _ := newRewardsServer(t, f)
	list := items(t, getJSON(t, c, http.MethodGet, url+"/api/notifications", "", http.StatusOK), "items")
	if len(list) != 5 {
		t.Fatalf("уведомлений %d", len(list))
	}
	xp := hasKeys(t, "xp", list[0], "id", "type", "created_at", "xp")
	up := hasKeys(t, "level_up", list[1], "id", "type", "created_at", "xp", "level")
	ach := hasKeys(t, "achievement", list[2], "id", "type", "created_at", "achievement")
	hasKeys(t, "chest_ready", list[3], "id", "type", "created_at")
	cos := hasKeys(t, "cosmetic_unlocked", list[4], "id", "type", "created_at", "cosmetic_id")
	u := hasKeys(t, "AchievementUnlock", ach["achievement"], "id", "title", "level")
	if xp["xp"] != 25.0 || xp["created_at"] != "2026-11-17T09:30:00Z" || up["level"] != 2.0 ||
		u["id"] != "streak" || u["title"] != "Серия" || u["level"] != 2.0 || cos["cosmetic_id"] != "accent-5" {
		t.Fatalf("уведомления: %v", list)
	}

	resp, b := call(t, c, http.MethodPost, url+"/api/notifications/seen", `{"ids":["01900000-0000-7000-8000-000000000001"]}`, nil)
	if resp.StatusCode != http.StatusNoContent || len(b) != 0 || !slices.Equal(f.seen, []string{"01900000-0000-7000-8000-000000000001"}) {
		t.Fatalf("отметка: %d %s, %v", resp.StatusCode, b, f.seen)
	}
	many := `{"ids":[` + `"01900000-0000-7000-8000-000000000001"`
	for range rewards.MaxSeenIDs {
		many += `,"01900000-0000-7000-8000-000000000001"`
	}
	for _, body := range []string{`{}`, `{"ids":null}`, `{"ids":["n-1"]}`, `{"ids":[1]}`, `[]`, many + `]}`} {
		if v := getJSON(t, c, http.MethodPost, url+"/api/notifications/seen", body, http.StatusBadRequest); v["code"] != "bad_request" {
			t.Errorf("%s: %v", body, v)
		}
	}
}

func TestLeagueFollowsContract(t *testing.T) {
	f := &rewardsFake{profile: profile.Default(), league: []rewards.LeagueRow{
		{SessionID: "other", DisplayName: "Тихий Волк", XP: 840},
	}}
	url, c, _ := newRewardsServer(t, f)
	l := hasKeys(t, "League", getJSON(t, c, http.MethodGet, url+"/api/league", "", http.StatusOK),
		"name", "week_ends_at", "promotion_places", "demotion_places", "entries", "me")
	entries := items(t, l, "entries")
	first := hasKeys(t, "entry", entries[0], "rank", "display_name", "xp", "is_me")
	mine := hasKeys(t, "entry", entries[1], "rank", "display_name", "xp", "is_me")
	me := hasKeys(t, "me", l["me"], "rank", "xp")
	end, err := time.Parse(time.RFC3339, l["week_ends_at"].(string))
	if l["name"] != "Бронзовая лига" || err != nil || end.Weekday() != time.Sunday || end.Hour() != 19 ||
		l["promotion_places"] != 1.0 || l["demotion_places"] != 0.0 ||
		first["display_name"] != "Тихий Волк" || first["is_me"] != false || mine["is_me"] != true || mine["rank"] != 2.0 ||
		me["rank"] != 2.0 || me["xp"] != 0.0 {
		t.Fatalf("лига: %v", l)
	}
}

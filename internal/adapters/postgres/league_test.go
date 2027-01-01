package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/postgres"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// XP за неделю и за прошлую берутся по дням UTC+5; чужие недели не входят, а сам пользователь есть и без XP.
func TestLeagueRows(t *testing.T) {
	e := newStudyEnv(t)
	st := postgres.NewRewardsStore(e.pool)
	week := time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC) // понедельник
	exec(t, e.pool, `insert into xp_daily (session_id, day, xp) values
		('other', '2026-11-08', 1000),  -- две недели назад
		('other', '2026-11-09', 200),   -- прошлая неделя
		('other', '2026-11-15', 100),   -- прошлая неделя, воскресенье
		('other', '2026-11-16', 30),    -- эта неделя
		('other', '2026-11-22', 20),    -- эта неделя, воскресенье
		('other', '2026-11-23', 500)    -- следующая`)
	rows, err := st.LeagueRows(context.Background(), week, "me")
	if err != nil || len(rows) != 2 {
		t.Fatalf("строки: %+v, %v", rows, err)
	}
	got := map[string]rewards.LeagueRow{}
	for _, r := range rows {
		got[r.SessionID] = r
	}
	if o := got["other"]; o.XP != 50 || o.LastWeekXP != 300 || o.DisplayName != "Ник" {
		t.Fatalf("другой: %+v", o)
	}
	if me := got["me"]; me.XP != 0 || me.LastWeekXP != 0 || me.DisplayName != "Ник" {
		t.Fatalf("сам без XP: %+v", me)
	}
	// другой — в серебряной (300 XP за прошлую неделю), я — в бронзовой один
	if l := rewards.Standings(rows, "me", week); l.Name != "Бронзовая лига" || l.Me.Rank != 1 || len(l.Entries) != 1 {
		t.Fatalf("моя таблица: %+v", l)
	}
	if l := rewards.Standings(rows, "other", week); l.Name != "Серебряная лига" || l.Me.XP != 50 || len(l.Entries) != 1 || l.Demotion != 1 {
		t.Fatalf("таблица другого: %+v", l)
	}
}

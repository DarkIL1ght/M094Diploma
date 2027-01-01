package rewards_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

func TestTiersAndWeek(t *testing.T) {
	for _, c := range []struct {
		xp   int
		name string
	}{{0, "Бронзовая лига"}, {149, "Бронзовая лига"}, {150, "Серебряная лига"}, {1199, "Золотая лига"}, {5000, "Алмазная лига"}} {
		if got := rewards.TierFor(c.xp).Name; got != c.name {
			t.Errorf("%d XP: %s", c.xp, got)
		}
	}
	// 17 ноября 2026 — вторник, 22 ноября — воскресенье
	for _, d := range []int{16, 17, 22} {
		if got := rewards.WeekStart(date(d)); !got.Equal(date(16)) {
			t.Errorf("%d ноября: неделя с %v", d, got)
		}
	}
	if got := rewards.WeekStart(date(23)); !got.Equal(date(23)) {
		t.Errorf("понедельник 23-го: неделя с %v", got)
	}
	// неделя кончается в полночь понедельника по UTC+5 — 19:00 воскресенья по UTC
	l := rewards.Standings(nil, "me", date(16))
	if want := time.Date(2026, 11, 22, 19, 0, 0, 0, time.UTC); !l.WeekEndsAt.Equal(want) {
		t.Errorf("конец недели: %v", l.WeekEndsAt)
	}
}

func TestStandings(t *testing.T) {
	rows := []rewards.LeagueRow{
		{SessionID: "a", DisplayName: "Тихий Волк", XP: 840, LastWeekXP: 200},
		{SessionID: "b", DisplayName: "Быстрый Барс", XP: 540, LastWeekXP: 300},
		{SessionID: "c", DisplayName: "Альфа", XP: 540, LastWeekXP: 160},
		{SessionID: "d", DisplayName: "Сонный Кот", XP: 100, LastWeekXP: 499},
		{SessionID: "e", DisplayName: "Бронза", XP: 900, LastWeekXP: 10}, // другая лига
		{SessionID: "f", DisplayName: "Молчун", XP: 0, LastWeekXP: 200},  // на этой неделе без XP — не в таблице
		{SessionID: "me", DisplayName: "Я", XP: 0, LastWeekXP: 150},
	}
	l := rewards.Standings(rows, "b", date(16))
	if l.Name != "Серебряная лига" || len(l.Entries) != 4 || l.Promotion != 3 || l.Demotion != 1 {
		t.Fatalf("лига: %+v", l)
	}
	// у равных XP место общее, порядок — по нику
	want := []rewards.LeagueEntry{{1, "Тихий Волк", 840, false}, {2, "Альфа", 540, false}, {2, "Быстрый Барс", 540, true}, {4, "Сонный Кот", 100, false}}
	for i, e := range want {
		if l.Entries[i] != e {
			t.Errorf("место %d: %+v, ожидалось %+v", i+1, l.Entries[i], e)
		}
	}
	if l.Me != want[2] {
		t.Errorf("своя строка: %+v", l.Me)
	}
	// без XP на этой неделе — всё равно в таблице, последним
	if me := rewards.Standings(rows, "me", date(16)).Me; me.Rank != 5 || me.XP != 0 || !me.IsMe {
		t.Errorf("без XP: %+v", me)
	}
	// нового пользователя нет в строках вовсе
	if l := rewards.Standings(rows, "new", date(16)); l.Name != "Бронзовая лига" || l.Me.Rank != 2 || len(l.Entries) != 2 {
		t.Errorf("новичок: %+v", l)
	}
}

func TestStandingsTopAndOwnRow(t *testing.T) {
	var rows []rewards.LeagueRow
	for i := range 15 {
		rows = append(rows, rewards.LeagueRow{SessionID: fmt.Sprint(i), DisplayName: fmt.Sprintf("Ник %02d", i), XP: 100 - i})
	}
	l := rewards.Standings(rows, "12", date(16))
	if len(l.Entries) != rewards.LeagueTop || l.Me.Rank != 13 || l.Me.XP != 88 {
		t.Fatalf("своя строка вне верхних мест: %d мест, %+v", len(l.Entries), l.Me)
	}
	for _, e := range l.Entries {
		if e.IsMe {
			t.Fatalf("своя строка в верхних местах: %+v", e)
		}
	}
}

// leagueFake считает запросы рейтинга.
type leagueFake struct {
	calls int
	rows  []rewards.LeagueRow
}

func (f *leagueFake) LeagueRows(_ context.Context, _ time.Time, me string) ([]rewards.LeagueRow, error) {
	f.calls++
	out := append([]rewards.LeagueRow(nil), f.rows...)
	for _, r := range out {
		if r.SessionID == me {
			return out, nil
		}
	}
	return append(out, rewards.LeagueRow{SessionID: me, DisplayName: "Новичок"}), nil
}

type storeWithLeague struct {
	rewards.Store
	*leagueFake
}

func (s storeWithLeague) LeagueRows(ctx context.Context, w time.Time, me string) ([]rewards.LeagueRow, error) {
	return s.leagueFake.LeagueRows(ctx, w, me)
}

func TestLeagueCache(t *testing.T) {
	now := date(17).Add(10 * time.Hour)
	f := &leagueFake{rows: []rewards.LeagueRow{{SessionID: "a", DisplayName: "Волк", XP: 50}, {SessionID: "b", DisplayName: "Барс", XP: 40}}}
	svc := rewards.New(storeWithLeague{leagueFake: f}, rewards.WithClock(func() time.Time { return now }))
	ctx := context.Background()
	if l, err := svc.League(ctx, "a"); err != nil || l.Me.Rank != 1 {
		t.Fatalf("первый запрос: %+v, %v", l, err)
	}
	f.rows[1].XP = 90 // в базе XP вырос, но минута ещё не прошла
	if l, _ := svc.League(ctx, "b"); f.calls != 1 || l.Me.XP != 40 {
		t.Fatalf("из кэша: %d запросов, %+v", f.calls, l.Me)
	}
	// новичка в кэше нет: берётся его строка, остальной рейтинг — из кэша
	if l, _ := svc.League(ctx, "new"); f.calls != 2 || l.Me.Rank != 3 || l.Me.DisplayName != "Новичок" {
		t.Fatalf("новичок: %d запросов, %+v", f.calls, l.Me)
	}
	now = now.Add(time.Minute)
	if l, _ := svc.League(ctx, "b"); f.calls != 3 || l.Me.Rank != 1 || l.Me.XP != 90 {
		t.Fatalf("через минуту: %d запросов, %+v", f.calls, l.Me)
	}
}

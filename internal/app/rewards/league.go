package rewards

import (
	"context"
	"sort"
	"time"
)

// Лига недели (B-11). Отдельных таблиц нет: рейтинг считается из xp_daily. Лига пользователя на этой неделе — по его XP
// за прошлую неделю, поэтому её не нужно хранить: кто на этой неделе набрал XP выше верхней границы своей лиги, на
// следующей окажется выше (зона повышения), кто ниже нижней — ниже (зона понижения).

// Tier — лига: XP за прошлую неделю от Min до Max (Max 0 — без верхней границы).
type Tier struct {
	Name     string
	Min, Max int
}

// Tiers — лиги по возрастанию.
var Tiers = []Tier{
	{Name: "Бронзовая лига", Min: 0, Max: 150},
	{Name: "Серебряная лига", Min: 150, Max: 500},
	{Name: "Золотая лига", Min: 500, Max: 1200},
	{Name: "Алмазная лига", Min: 1200},
}

// TierFor — лига по XP за прошлую неделю.
func TierFor(lastWeekXP int) Tier {
	t := Tiers[0]
	for _, c := range Tiers {
		if lastWeekXP >= c.Min {
			t = c
		}
	}
	return t
}

// LeagueTop — сколько верхних мест показывается; своя строка приходит отдельно.
const LeagueTop = 10

// leagueTTL — сколько живёт посчитанный рейтинг: контракт разрешает данные до минуты.
const leagueTTL = time.Minute

// LeagueRow — XP пользователя за эту и прошлую неделю.
type LeagueRow struct {
	SessionID, DisplayName string
	XP, LastWeekXP         int
}

// LeagueEntry — место в таблице лиги.
type LeagueEntry struct {
	Rank        int
	DisplayName string
	XP          int
	IsMe        bool
}

// League — таблица лиги пользователя.
type League struct {
	Name                string
	WeekEndsAt          time.Time
	Promotion, Demotion int // сколько верхних и нижних мест уже в зоне повышения и понижения
	Entries             []LeagueEntry
	Me                  LeagueEntry
}

// WeekStart — понедельник недели, в которую попадает день day (rewards.Day).
func WeekStart(day time.Time) time.Time {
	offset := (int(day.Weekday()) + 6) % 7 // понедельник — 0
	return day.AddDate(0, 0, -offset)
}

// weekEnd — когда кончается неделя, начатая в start: полночь следующего понедельника по UTC+5.
func weekEnd(start time.Time) time.Time {
	y, m, d := start.AddDate(0, 0, 7).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, zone).UTC()
}

// Standings — таблица лиги для me по строкам всех пользователей за неделю. В лиге — те, кто в той же лиге и набрал XP на
// этой неделе, и сам me, даже без XP. Места — по XP, у равных XP место общее; при равенстве порядок — по нику.
func Standings(rows []LeagueRow, me string, weekStart time.Time) League {
	mine, found := LeagueRow{SessionID: me}, false
	for _, r := range rows {
		if r.SessionID == me {
			mine, found = r, true
		}
	}
	tier := TierFor(mine.LastWeekXP)
	var group []LeagueRow
	for _, r := range rows {
		if r.SessionID == me || r.XP > 0 && TierFor(r.LastWeekXP) == tier {
			group = append(group, r)
		}
	}
	if !found {
		group = append(group, mine)
	}
	sort.SliceStable(group, func(i, j int) bool {
		if group[i].XP != group[j].XP {
			return group[i].XP > group[j].XP
		}
		return group[i].DisplayName < group[j].DisplayName
	})
	l := League{Name: tier.Name, WeekEndsAt: weekEnd(weekStart)}
	rank := 0
	for i, r := range group {
		if i == 0 || r.XP != group[i-1].XP {
			rank = i + 1
		}
		e := LeagueEntry{Rank: rank, DisplayName: r.DisplayName, XP: r.XP, IsMe: r.SessionID == me}
		if e.IsMe {
			l.Me = e
		}
		if i < LeagueTop {
			l.Entries = append(l.Entries, e)
		}
		switch {
		case tier.Max > 0 && r.XP >= tier.Max:
			l.Promotion++
		case r.XP < tier.Min:
			l.Demotion++
		}
	}
	return l
}

// LeagueStore — XP всех пользователей за неделю.
type LeagueStore interface {
	// LeagueRows — пользователи, у которых есть XP на неделе weekStart или на прошлой. Ник me возвращается, даже если
	// XP у него нет.
	LeagueRows(ctx context.Context, weekStart time.Time, me string) ([]LeagueRow, error)
}

// leagueCache — последний посчитанный рейтинг недели. Свой ник и XP берутся из него же: XP за последнюю минуту может
// ещё не войти, контракт это разрешает.
type leagueCache struct {
	week time.Time
	at   time.Time
	rows []LeagueRow
}

// League — лига недели пользователя. Рейтинг всех пользователей читается не чаще раза в минуту.
func (s *Service) League(ctx context.Context, sessionID string) (League, error) {
	now := s.now()
	week := WeekStart(Day(now))
	s.leagueMu.Lock()
	c := s.league
	s.leagueMu.Unlock()
	fresh := c != nil && c.week.Equal(week) && now.Sub(c.at) < leagueTTL
	if !fresh || !hasRow(c.rows, sessionID) {
		rows, err := s.leagueStore.LeagueRows(ctx, week, sessionID)
		if err != nil {
			return League{}, err
		}
		if !fresh {
			c = &leagueCache{week: week, at: now, rows: rows}
			s.leagueMu.Lock()
			s.league = c
			s.leagueMu.Unlock()
		} else {
			// новый пользователь: в кэше его ещё нет, берём только его строку, остальной рейтинг — из кэша
			for _, r := range rows {
				if r.SessionID == sessionID {
					c = &leagueCache{week: c.week, at: c.at, rows: append(c.rows[:len(c.rows):len(c.rows)], r)}
				}
			}
		}
	}
	return Standings(c.rows, sessionID, week), nil
}

func hasRow(rows []LeagueRow, sessionID string) bool {
	for _, r := range rows {
		if r.SessionID == sessionID {
			return true
		}
	}
	return false
}

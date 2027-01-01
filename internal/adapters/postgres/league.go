package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

var _ rewards.LeagueStore = (*RewardsStore)(nil)

// LeagueRows — XP за неделю weekStart и за прошлую по xp_daily (индекс xp_daily_day_idx) и ники; me — всегда, даже
// без XP. day — дата по UTC+5, как и у недели.
func (s *RewardsStore) LeagueRows(ctx context.Context, weekStart time.Time, me string) ([]rewards.LeagueRow, error) {
	rows, err := s.pool.Query(ctx, `
		with w as (
		    select session_id,
		           coalesce(sum(xp) filter (where day >= $2), 0)::int as xp,
		           coalesce(sum(xp) filter (where day < $2), 0)::int as last_xp
		    from xp_daily where day >= $1 and day < $3
		    group by session_id
		)
		select s.id, s.display_name, coalesce(w.xp, 0), coalesce(w.last_xp, 0)
		from sessions s left join w on w.session_id = s.id
		where w.session_id is not null or s.id = $4`,
		weekStart.AddDate(0, 0, -7), weekStart, weekStart.AddDate(0, 0, 7), me)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (rewards.LeagueRow, error) {
		var l rewards.LeagueRow
		err := r.Scan(&l.SessionID, &l.DisplayName, &l.XP, &l.LastWeekXP)
		return l, err
	})
}

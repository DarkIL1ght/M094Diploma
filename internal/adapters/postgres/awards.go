package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// Достижения, косметика и уведомления (B-10): achievements, cosmetic_unlocks, notifications
// (migrations/00005_rewards.sql). Выдаёт их award в транзакции самого события, после credit и после того, как событие
// записано (иначе статистика его бы не увидела).

var _ rewards.AwardsStore = (*RewardsStore)(nil)

// statsSQL — статистика для достижений (rewards.Stats); $1 — сессия. Тест считается, если в нём был хотя бы один ответ;
// «ночной» — завершён с 00:00 до 05:00 по UTC+5. Разделы — все строки section_marks: строка остаётся и после снятия
// отметки, как и XP за неё. Индексы: test_attempts (session_id, started_at), первичный ключ test_questions (attempt_id, …).
const statsSQL = `
	select coalesce((select best_streak from progress where session_id = $1), 0),
	       coalesce((select xp from progress where session_id = $1), 0)::int,
	       (select count(*) from test_attempts a where a.session_id = $1 and a.status = 'finished'
	            and exists (select 1 from test_questions q where q.attempt_id = a.id and cardinality(q.selected) > 0))::int,
	       (select count(*) from test_attempts a where a.session_id = $1 and a.status = 'finished'
	            and a.correct >= 5 and a.correct = (select count(*) from test_questions q where q.attempt_id = a.id))::int,
	       (select count(*) from test_attempts a where a.session_id = $1 and a.status = 'finished'
	            and extract(hour from (a.finished_at at time zone 'UTC') + interval '5 hours') < 5
	            and exists (select 1 from test_questions q where q.attempt_id = a.id and cardinality(q.selected) > 0))::int,
	       (select count(*) from section_marks where session_id = $1)::int,
	       coalesce((select sum(correct) from question_progress where session_id = $1), 0)::int,
	       (select count(*) from kt_attempts where session_id = $1 and status <> 'active')::int,
	       (select count(*) from kt_attempts where session_id = $1 and status <> 'active' and passed)::int`

func readStats(ctx context.Context, tx pgx.Tx, sessionID string) (rewards.Stats, error) {
	var s rewards.Stats
	var xp int
	err := tx.QueryRow(ctx, statsSQL, sessionID).Scan(&s.BestStreak, &xp, &s.Tests, &s.PerfectTests, &s.NightTests,
		&s.Sections, &s.Correct, &s.KTs, &s.KTPassed)
	s.Level = rewards.Level(xp)
	return s, err
}

func readLevels(ctx context.Context, tx pgx.Tx, sessionID string) (map[string]rewards.AchievementLevel, error) {
	rows, err := tx.Query(ctx, `select achievement_id, level, updated_at from achievements where session_id = $1`, sessionID)
	if err != nil {
		return nil, err
	}
	have := map[string]rewards.AchievementLevel{}
	var id string
	var l rewards.AchievementLevel
	_, err = pgx.ForEachRow(rows, []any{&id, &l.Level, &l.At}, func() error {
		have[id] = l
		return nil
	})
	return have, err
}

// note добавляет уведомление.
func note(ctx context.Context, tx pgx.Tx, sessionID string, n rewards.Notification) error {
	var xp, level, achLevel *int
	var achID, cosmetic *string
	switch n.Type {
	case rewards.NoteXP:
		xp = &n.XP
	case rewards.NoteLevelUp:
		xp, level = &n.XP, &n.Level
	case rewards.NoteAchievement:
		achID, achLevel = &n.Achievement.ID, &n.Achievement.Level
	case rewards.NoteCosmeticUnlocked:
		cosmetic = &n.CosmeticID
	}
	_, err := tx.Exec(ctx, `
		insert into notifications (session_id, type, created_at, xp, level, achievement_id, achievement_level, cosmetic_id)
		values ($1, $2, $3, $4, $5, $6, $7, $8)`, sessionID, n.Type, n.CreatedAt, xp, level, achID, achLevel, cosmetic)
	return err
}

// award выдаёт достижения и косметику по нынешней статистике и возвращает новые уровни достижений. Вызывается в той же
// транзакции, что и событие, под блокировкой lockRewards (её берёт credit): два события не выдадут одно дважды.
func award(ctx context.Context, tx pgx.Tx, sessionID string, at time.Time) ([]rewards.Unlock, error) {
	have, err := readLevels(ctx, tx, sessionID)
	if err != nil {
		return nil, err
	}
	stats, err := readStats(ctx, tx, sessionID)
	if err != nil {
		return nil, err
	}
	levels := map[string]int{}
	for id, l := range have {
		levels[id] = l.Level
	}
	unlocks := rewards.Unlocks(levels, stats)
	for _, u := range unlocks {
		if _, err := tx.Exec(ctx, `
			insert into achievements (session_id, achievement_id, level, unlocked_at, updated_at) values ($1, $2, $3, $4, $4)
			on conflict (session_id, achievement_id) do update set level = excluded.level, updated_at = excluded.updated_at`,
			sessionID, u.ID, u.Level, at); err != nil {
			return nil, err
		}
		if err := note(ctx, tx, sessionID, rewards.Notification{Type: rewards.NoteAchievement, CreatedAt: at, Achievement: u}); err != nil {
			return nil, err
		}
		levels[u.ID] = u.Level
	}
	// косметика за уровень и достижения; выданная раньше не выдаётся снова (первичный ключ)
	rows, err := tx.Query(ctx, `
		insert into cosmetic_unlocks (session_id, cosmetic_id, unlocked_at)
		select $1, id, $3 from unnest($2::text[]) as id
		on conflict do nothing
		returning cosmetic_id`, sessionID, rewards.Earned(stats.Level, levels), at)
	if err != nil {
		return nil, err
	}
	fresh, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	for _, id := range fresh {
		if err := note(ctx, tx, sessionID, rewards.Notification{Type: rewards.NoteCosmeticUnlocked, CreatedAt: at, CosmeticID: id}); err != nil {
			return nil, err
		}
	}
	return unlocks, nil
}

// unlocksJSON — достижения в итоге теста и КТ (колонка achievements).
type unlockJSON struct {
	ID    string `json:"id"`
	Level int    `json:"level"`
}

func encodeUnlocks(us []rewards.Unlock) []byte {
	out := make([]unlockJSON, len(us))
	for i, u := range us {
		out[i] = unlockJSON(u)
	}
	b, _ := json.Marshal(out) // срез структур из строк и чисел закодируется всегда
	return b
}

func decodeUnlocks(b []byte) ([]rewards.Unlock, error) {
	var in []unlockJSON
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	if len(in) == 0 {
		return nil, nil // как у award без новых достижений: повторный итог равен первому
	}
	out := make([]rewards.Unlock, len(in))
	for i, u := range in {
		out[i] = rewards.Unlock(u)
	}
	return out, nil
}

func (s *RewardsStore) Achievements(ctx context.Context, sessionID string) (rewards.Stats, map[string]rewards.AchievementLevel, error) {
	var stats rewards.Stats
	var have map[string]rewards.AchievementLevel
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if have, err = readLevels(ctx, tx, sessionID); err != nil {
			return err
		}
		stats, err = readStats(ctx, tx, sessionID)
		return err
	})
	return stats, have, err
}

func (s *RewardsStore) Cosmetics(ctx context.Context, sessionID string) (map[string]bool, rewards.Selection, error) {
	unlocked := map[string]bool{}
	var sel rewards.Selection
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select accent, pattern, coalesce(avatar_frame, '') from sessions where id = $1`, sessionID).
			Scan(&sel.Accent, &sel.Pattern, &sel.Frame); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select cosmetic_id from cosmetic_unlocks where session_id = $1`, sessionID)
		if err != nil {
			return err
		}
		var id string
		_, err = pgx.ForEachRow(rows, []any{&id}, func() error {
			unlocked[id] = true
			return nil
		})
		return err
	})
	return unlocked, sel, err
}

func (s *RewardsStore) Notifications(ctx context.Context, sessionID string, now time.Time) ([]rewards.Notification, error) {
	// пока идёт пробный КТ, тосты о наградах выключены (карта экранов, K3): уведомления ждут его итога
	rows, err := s.pool.Query(ctx, `
		select n.id::text, n.type, n.created_at, coalesce(n.xp, 0), coalesce(n.level, 0), coalesce(n.achievement_id, ''),
		       coalesce(n.achievement_level, 0), coalesce(n.cosmetic_id, '')
		from notifications n
		where n.session_id = $1 and n.seen_at is null
		  and not exists (select 1 from kt_attempts k where k.session_id = $1 and k.status = 'active' and k.deadline_at > $2)
		order by n.created_at, n.id
		limit $3`, sessionID, now, rewards.MaxSeenIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (rewards.Notification, error) {
		var n rewards.Notification
		err := r.Scan(&n.ID, &n.Type, &n.CreatedAt, &n.XP, &n.Level, &n.Achievement.ID, &n.Achievement.Level, &n.CosmeticID)
		n.CreatedAt = n.CreatedAt.UTC()
		return n, err
	})
}

func (s *RewardsStore) MarkSeen(ctx context.Context, sessionID string, ids []string, now time.Time) error {
	_, err := s.pool.Exec(ctx, `
		update notifications set seen_at = $3 where session_id = $1 and id = any($2::uuid[]) and seen_at is null`,
		sessionID, ids, now)
	return err
}

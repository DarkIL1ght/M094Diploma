package postgres

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// RewardsStore — rewards.Store и profile.Store: XP и серия (progress, xp_daily), задания дня и сундук (daily_tasks,
// daily_chests, migrations/00005_rewards.sql), настройки (sessions). XP за учёбу, тесты и КТ начисляют их хранилища
// через credit.
type RewardsStore struct {
	pool *pgxpool.Pool
}

// NewRewardsStore создаёт хранилище геймификации поверх пула.
func NewRewardsStore(pool *pgxpool.Pool) *RewardsStore { return &RewardsStore{pool: pool} }

var (
	_ rewards.Store = (*RewardsStore)(nil)
	_ profile.Store = (*RewardsStore)(nil)
)

// lockRewards берёт строку сессии до конца транзакции: начисления одного пользователя идут по очереди, иначе два
// одновременных прочитали бы одни счётчики и одно потерялось бы. no key update не мешает вставкам строк, которые
// ссылаются на сессию. Блокировка берётся последней — после попытки и счётчиков ответов.
func lockRewards(ctx context.Context, tx pgx.Tx, sessionID string) (rewards.Goal, error) {
	var g rewards.Goal
	err := tx.QueryRow(ctx, `select daily_goal_type, daily_goal_value from sessions where id = $1 for no key update`,
		sessionID).Scan(&g.Type, &g.Value)
	return g, err
}

// credit начисляет событие в транзакции tx, в которой оно произошло, и возвращает XP пользователя до и после — вместе с
// заданиями дня, которые это событие выполнило.
func credit(ctx context.Context, tx pgx.Tx, sessionID string, e rewards.Event) (before, after int, err error) {
	old := rewards.State{Day: rewards.Day(e.At)}
	if old.Goal, err = lockRewards(ctx, tx, sessionID); err != nil {
		return 0, 0, err
	}
	var last *time.Time
	err = tx.QueryRow(ctx, `
		select coalesce(p.xp, 0), coalesce(p.streak_days, 0), coalesce(p.best_streak, 0), p.last_active_on,
		       coalesce(d.xp, 0), coalesce(d.minutes, 0)
		from (select $1::text as id) s
		left join progress p on p.session_id = s.id
		left join xp_daily d on d.session_id = s.id and d.day = $2`, sessionID, old.Day).
		Scan(&old.XP, &old.Streak, &old.BestStreak, &last, &old.DayXP, &old.DayMinutes)
	if err != nil {
		return 0, 0, err
	}
	if last != nil {
		old.LastActive = *last
	}
	if old.Tasks, err = ensureTasks(ctx, tx, sessionID, old.Day); err != nil {
		return 0, 0, err
	}

	s := rewards.Apply(old, e)
	for i, t := range s.Tasks {
		if t == old.Tasks[i] {
			continue
		}
		if _, err := tx.Exec(ctx, `
			update daily_tasks set progress = $4, done_at = case when $5 then $6::timestamptz end
			where session_id = $1 and day = $2 and kind = $3`, sessionID, s.Day, t.Kind, t.Progress, t.Done(), e.At); err != nil {
			return 0, 0, err
		}
	}
	// без изменений строк не создаём: строка в progress значит, что сессия не пустая (DeleteUnused)
	if s.DayXP != old.DayXP || s.DayMinutes != old.DayMinutes {
		if _, err := tx.Exec(ctx, `
			insert into xp_daily (session_id, day, xp, minutes) values ($1, $2, $3, $4)
			on conflict (session_id, day) do update set xp = excluded.xp, minutes = excluded.minutes`,
			sessionID, s.Day, s.DayXP, s.DayMinutes); err != nil {
			return 0, 0, err
		}
	}
	if s.XP != old.XP || !s.LastActive.Equal(old.LastActive) {
		last = nil
		if !s.LastActive.IsZero() {
			last = &s.LastActive
		}
		if _, err := tx.Exec(ctx, `
			insert into progress (session_id, xp, streak_days, best_streak, last_active_on) values ($1, $2, $3, $4, $5)
			on conflict (session_id) do update set xp = excluded.xp, streak_days = excluded.streak_days,
			    best_streak = excluded.best_streak, last_active_on = excluded.last_active_on`,
			sessionID, s.XP, s.Streak, s.BestStreak, last); err != nil {
			return 0, 0, err
		}
	}
	if err := creditNotes(ctx, tx, sessionID, e.At, old, s); err != nil {
		return 0, 0, err
	}
	return old.XP, s.XP, nil
}

// creditNotes — уведомления о начислении (B-10): XP, новый уровень и сундук, который это событие сделало готовым.
func creditNotes(ctx context.Context, tx pgx.Tx, sessionID string, at time.Time, old, s rewards.State) error {
	gained := s.XP - old.XP
	if gained <= 0 {
		return nil
	}
	if err := note(ctx, tx, sessionID, rewards.Notification{Type: rewards.NoteXP, CreatedAt: at, XP: gained}); err != nil {
		return err
	}
	if level := rewards.Level(s.XP); level > rewards.Level(old.XP) {
		if err := note(ctx, tx, sessionID, rewards.Notification{Type: rewards.NoteLevelUp, CreatedAt: at, XP: gained, Level: level}); err != nil {
			return err
		}
	}
	// до выполнения всех заданий сундук открыть нельзя, поэтому «не был готов» значит и «не открыт»
	before, after := rewards.Daily{Tasks: old.Tasks}, rewards.Daily{Tasks: s.Tasks}
	if before.Chest() != rewards.ChestReady && after.Chest() == rewards.ChestReady {
		return note(ctx, tx, sessionID, rewards.Notification{Type: rewards.NoteChestReady, CreatedAt: at})
	}
	return nil
}

// readTasks — задания дня по порядку; пусто — ещё не выбраны.
func readTasks(ctx context.Context, tx pgx.Tx, sessionID string, day time.Time) ([]rewards.Task, error) {
	rows, err := tx.Query(ctx, `
		select kind, target, progress, xp from daily_tasks where session_id = $1 and day = $2 order by position`, sessionID, day)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (rewards.Task, error) {
		var t rewards.Task
		err := r.Scan(&t.Kind, &t.Target, &t.Progress, &t.XP)
		return t, err
	})
}

// ensureTasks возвращает задания дня, а если их ещё нет — выбирает и сохраняет. Нужна блокировка lockRewards: иначе два
// первых запроса дня выбирали бы их одновременно.
func ensureTasks(ctx context.Context, tx pgx.Tx, sessionID string, day time.Time) ([]rewards.Task, error) {
	tasks, err := readTasks(ctx, tx, sessionID, day)
	if err != nil || len(tasks) > 0 {
		return tasks, err
	}
	var unstudied int
	if err := tx.QueryRow(ctx, `
		select count(*)::int from sections s join topics t on t.id = s.topic_id
		where s.retired_at is null and t.retired_at is null and not exists (
		    select 1 from section_marks m where m.session_id = $1 and m.section_id = s.id)`, sessionID).Scan(&unstudied); err != nil {
		return nil, err
	}
	tasks = rewards.PickTasks(sessionID, day, unstudied)
	for i, t := range tasks {
		if _, err := tx.Exec(ctx, `
			insert into daily_tasks (session_id, day, position, kind, target, xp) values ($1, $2, $3, $4, $5, $6)`,
			sessionID, day, i+1, t.Kind, t.Target, t.XP); err != nil {
			return nil, err
		}
	}
	return tasks, nil
}

func (s *RewardsStore) Daily(ctx context.Context, sessionID string, now time.Time) (rewards.Daily, error) {
	day := rewards.Day(now)
	var d rewards.Daily
	read := func(tx pgx.Tx) error {
		var err error
		if d.Tasks, err = readTasks(ctx, tx, sessionID, day); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			select s.daily_goal_type, s.daily_goal_value, coalesce(d.xp, 0), coalesce(d.minutes, 0),
			       exists (select 1 from daily_chests c where c.session_id = s.id and c.day = $2)
			from sessions s left join xp_daily d on d.session_id = s.id and d.day = $2
			where s.id = $1`, sessionID, day).Scan(&d.Goal.Type, &d.Goal.Value, &d.XP, &d.Minutes, &d.ChestOpened)
	}
	if err := readOnly(ctx, s.pool, read); err != nil || len(d.Tasks) > 0 {
		return d, err
	}
	// первый запрос дня: задания ещё не выбраны
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockRewards(ctx, tx, sessionID); err != nil {
			return err
		}
		if _, err := ensureTasks(ctx, tx, sessionID, day); err != nil {
			return err
		}
		return read(tx)
	})
	return d, err
}

func (s *RewardsStore) OpenChest(ctx context.Context, sessionID string, now time.Time, xp int) (string, error) {
	day := rewards.Day(now)
	var cosmetic string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockRewards(ctx, tx, sessionID); err != nil {
			return err
		}
		var d rewards.Daily
		var err error
		if d.Tasks, err = readTasks(ctx, tx, sessionID, day); err != nil {
			return err
		}
		if d.Chest() != rewards.ChestReady {
			return rewards.ErrChestNotReady
		}
		// строка дня одна: второе нажатие, даже из другой вкладки, ничего не вставит и XP не получит
		tag, err := tx.Exec(ctx, `
			insert into daily_chests (session_id, day, opened_at, xp) values ($1, $2, $3, $4)
			on conflict (session_id, day) do nothing`, sessionID, day, now, xp)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return rewards.ErrChestNotReady
		}
		if _, _, err = credit(ctx, tx, sessionID, rewards.Event{At: now, XP: xp}); err != nil {
			return err
		}
		if cosmetic, err = chestCosmetic(ctx, tx, sessionID, day, now); err != nil {
			return err
		}
		_, err = award(ctx, tx, sessionID, now)
		return err
	})
	if err != nil {
		return "", err
	}
	return cosmetic, nil
}

// chestCosmetic выдаёт предмет из сундука (rewards.ChestCosmetic) и записывает его в daily_chests. Уведомления нет:
// предмет показывает ответ на открытие сундука.
func chestCosmetic(ctx context.Context, tx pgx.Tx, sessionID string, day, now time.Time) (string, error) {
	rows, err := tx.Query(ctx, `select cosmetic_id from cosmetic_unlocks where session_id = $1`, sessionID)
	if err != nil {
		return "", err
	}
	have, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return "", err
	}
	id := rewards.ChestCosmetic(func(id string) bool { return slices.Contains(have, id) })
	if id == "" {
		return "", nil
	}
	if _, err := tx.Exec(ctx, `insert into cosmetic_unlocks (session_id, cosmetic_id, unlocked_at) values ($1, $2, $3)`,
		sessionID, id, now); err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `update daily_chests set cosmetic_id = $3 where session_id = $1 and day = $2`, sessionID, day, id)
	return id, err
}

// settingsCols — колонки настроек в порядке settingsDest.
const settingsCols = `s.onboarded, s.theme, s.accent, s.pattern, s.avatar_frame, s.focus_mode, s.exam_date, s.daily_goal_type, s.daily_goal_value`

func settingsDest(onboarded *bool, st *profile.Settings) []any {
	return []any{onboarded, &st.Theme, &st.Accent, &st.Pattern, &st.AvatarFrame, &st.FocusMode, &st.ExamDate, &st.Goal.Type, &st.Goal.Value}
}

func (s *RewardsStore) Profile(ctx context.Context, sessionID string, now time.Time) (profile.Profile, error) {
	var p profile.Profile
	var last *time.Time
	err := s.pool.QueryRow(ctx, `
		select `+settingsCols+`, coalesce(p.xp, 0), coalesce(p.streak_days, 0), coalesce(p.best_streak, 0), p.last_active_on
		from sessions s left join progress p on p.session_id = s.id
		where s.id = $1`, sessionID).
		Scan(append(settingsDest(&p.Onboarded, &p.Settings), &p.XP, &p.Streak, &p.BestStreak, &last)...)
	if err != nil {
		return profile.Profile{}, err
	}
	if last != nil {
		p.Streak = rewards.CurrentStreak(p.Streak, *last, rewards.Day(now))
	}
	return p, nil
}

func (s *RewardsStore) UpdateSettings(ctx context.Context, sessionID string, p profile.Patch, now time.Time) (profile.Settings, error) {
	var st profile.Settings
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// блокировка: два одновременных изменения разных настроек не затрут друг друга
		var onboarded bool
		if err := tx.QueryRow(ctx, `select `+settingsCols+` from sessions s where s.id = $1 for no key update`, sessionID).
			Scan(settingsDest(&onboarded, &st)...); err != nil {
			return err
		}
		if ids := p.Cosmetics(st); len(ids) > 0 {
			var open int
			if err := tx.QueryRow(ctx, `
				select count(*)::int from cosmetic_unlocks where session_id = $1 and cosmetic_id = any($2::text[])`,
				sessionID, ids).Scan(&open); err != nil {
				return err
			}
			if open < len(ids) {
				return profile.ErrLocked
			}
		}
		p.Apply(&st)
		if p.Onboarded != nil {
			onboarded = *p.Onboarded
		}
		if _, err := tx.Exec(ctx, `
			update sessions set onboarded = $2, theme = $3, accent = $4, pattern = $5, avatar_frame = $6, focus_mode = $7,
			    exam_date = $8, daily_goal_type = $9, daily_goal_value = $10
			where id = $1`, sessionID, onboarded, st.Theme, st.Accent, st.Pattern, st.AvatarFrame, st.FocusMode, st.ExamDate,
			st.Goal.Type, st.Goal.Value); err != nil {
			return err
		}
		if p.Goal == nil {
			return nil
		}
		// цель уменьшили, и она уже выполнена: ждать следующего действия, чтобы засчитать день, не нужно
		if _, _, err := credit(ctx, tx, sessionID, rewards.Event{At: now}); err != nil {
			return err
		}
		_, err := award(ctx, tx, sessionID, now) // серия могла вырасти
		return err
	})
	return st, err
}

package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// KTStore — kt.Store: попытки и задания пробного КТ (kt_attempts, kt_tasks, migrations/00004_kt.sql). Ответы пополняют
// те же счётчики question_progress, что и тесты.
type KTStore struct {
	pool *pgxpool.Pool
}

// NewKTStore создаёт хранилище пробного КТ поверх пула.
func NewKTStore(pool *pgxpool.Pool) *KTStore { return &KTStore{pool: pool} }

var _ kt.Store = (*KTStore)(nil)

func (s *KTStore) Candidates(ctx context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error) {
	return queryCandidates(ctx, s.pool, candidates+`q.subject = any($2::text[])
		order by q.subject, t.position nulls last, q.id`, sessionID, subjects)
}

func (s *KTStore) Active(ctx context.Context, sessionID string) (id string, deadline time.Time, err error) {
	err = s.pool.QueryRow(ctx, `select id::text, deadline_at from kt_attempts where session_id = $1 and status = 'active'`,
		sessionID).Scan(&id, &deadline)
	if isNoRows(err) {
		return "", time.Time{}, nil
	}
	return id, deadline, err
}

func (s *KTStore) Create(ctx context.Context, sessionID string, a kt.NewAttempt) (string, bool, error) {
	var id string
	created := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// конфликт по индексу «одна незавершённая попытка на сессию»: КТ начали в соседней вкладке
		err := tx.QueryRow(ctx, `
			insert into kt_attempts (session_id, track, started_at, deadline_at, max_points)
			values ($1, $2, $3, $4, $5)
			on conflict (session_id) where status = 'active' do nothing
			returning id::text`, sessionID, a.Track, a.StartedAt, a.DeadlineAt, a.MaxPoints).Scan(&id)
		if isNoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		created = true
		// вопрос могли вывести из оборота между подбором и вставкой: в вариант он не попадает, номера идут подряд
		tag, err := tx.Exec(ctx, `
			insert into kt_tasks (attempt_id, position, block, question_id)
			select $1::uuid, row_number() over (order by k.pos), q.subject, q.id
			from unnest($2::text[]) with ordinality as k(ext_id, pos)
			join questions q on q.ext_id = k.ext_id and q.retired_at is null`, id, a.QuestionIDs)
		if err != nil {
			return err
		}
		switch n := int(tag.RowsAffected()); {
		case n == 0:
			return kt.ErrNoQuestions // пустую попытку не сохраняем: откат вместе со строкой kt_attempts
		case n < len(a.QuestionIDs): // максимум — только за задания, которые остались в варианте
			blocks, points := make([]string, 0, len(a.BlockPoints)), make([]int, 0, len(a.BlockPoints))
			for block, p := range a.BlockPoints {
				blocks, points = append(blocks, block), append(points, p)
			}
			_, err = tx.Exec(ctx, `
				update kt_attempts set max_points = (
				    select sum(p.points) from kt_tasks k
				    join unnest($2::text[], $3::int[]) as p(block, points) on p.block = k.block::text
				    where k.attempt_id = $1)
				where id = $1`, id, blocks, points)
		}
		return err
	})
	if err != nil {
		return "", false, err
	}
	if created {
		return id, true, nil
	}
	id, _, err = s.Active(ctx, sessionID)
	return id, false, err
}

// ktAttemptCols — попытка a; итоговые колонки пусты, пока она идёт.
const ktAttemptCols = `a.id::text, a.track, a.status, a.started_at, a.deadline_at, coalesce(a.finished_at, a.started_at),
	coalesce(a.total, 0), a.max_points, coalesce(a.passed, false)`

func scanKTAttempt(r pgx.Row, extra ...any) (kt.Attempt, error) {
	var a kt.Attempt
	var finished time.Time
	dest := append([]any{&a.ID, &a.Track, &a.Status, &a.StartedAt, &a.DeadlineAt, &finished, &a.Total, &a.MaxPoints, &a.Passed}, extra...)
	err := r.Scan(dest...)
	if a.Status != kt.Active {
		a.FinishedAt = finished
	}
	return a, err
}

// ktAttempt читает попытку сессии; ErrNotFound — нет такой или она чужая.
func ktAttempt(ctx context.Context, db pgx.Tx, sessionID, attemptID string) (kt.Attempt, error) {
	if !uuidRe.MatchString(attemptID) {
		return kt.Attempt{}, kt.ErrNotFound
	}
	a, err := scanKTAttempt(db.QueryRow(ctx, `select `+ktAttemptCols+` from kt_attempts a where a.id = $1 and a.session_id = $2`,
		attemptID, sessionID))
	if isNoRows(err) {
		return kt.Attempt{}, kt.ErrNotFound
	}
	return a, err
}

func (s *KTStore) Attempt(ctx context.Context, sessionID, attemptID string) (kt.Attempt, []kt.TaskState, error) {
	var a kt.Attempt
	var tasks []kt.TaskState
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if a, err = ktAttempt(ctx, tx, sessionID, attemptID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			select q.ext_id, k.block::text, k.position, cardinality(k.selected) > 0, k.flagged
			from kt_tasks k join questions q on q.id = k.question_id
			where k.attempt_id = $1 order by k.position`, a.ID)
		if err != nil {
			return err
		}
		tasks, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (kt.TaskState, error) {
			var t kt.TaskState
			err := r.Scan(&t.ID, &t.Block, &t.Position, &t.Answered, &t.Flagged)
			return t, err
		})
		return err
	})
	return a, tasks, err
}

func (s *KTStore) List(ctx context.Context, sessionID string) ([]kt.ListItem, error) {
	rows, err := s.pool.Query(ctx, `
		select `+ktAttemptCols+`, count(k.position)::int, (count(*) filter (where cardinality(k.selected) > 0))::int
		from kt_attempts a left join kt_tasks k on k.attempt_id = a.id
		where a.session_id = $1
		group by a.id
		order by a.started_at desc, a.id desc`, sessionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (kt.ListItem, error) {
		var it kt.ListItem
		var err error
		it.Attempt, err = scanKTAttempt(r, &it.Tasks, &it.Answered)
		return it, err
	})
}

func (s *KTStore) Task(ctx context.Context, sessionID, attemptID, taskID string) (kt.Task, error) {
	var t kt.Task
	if !uuidRe.MatchString(attemptID) {
		return t, kt.ErrNotFound
	}
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		t.Question, t.Selected, err = scanQuestion(tx.QueryRow(ctx, `select `+questionCols+`, tq.block::text, tq.position, tq.flagged, tq.plays
			from kt_tasks tq join kt_attempts a on a.id = tq.attempt_id `+questionJoins+`
			where a.id = $1 and a.session_id = $2 and q.ext_id = $3`, attemptID, sessionID, taskID),
			&t.Block, &t.Position, &t.Flagged, &t.Plays)
		if isNoRows(err) {
			return kt.ErrNotFound
		}
		if err != nil {
			return err
		}
		t.ID, t.Answered = t.Question.ID, len(t.Selected) > 0
		// ext_id вопроса уникален (questions.ext_id unique, 00002), а то, что вопрос из этой попытки, проверил запрос выше
		rows, err := tx.Query(ctx, `
			select o.ext_id, o.text_md from question_options o join questions q on q.id = o.question_id
			where q.ext_id = $1 order by o.position`, taskID)
		if err != nil {
			return err
		}
		t.Question.Options, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (quiz.Option, error) {
			var o quiz.Option
			err := r.Scan(&o.ID, &o.TextMD)
			return o, err
		})
		return err
	})
	return t, err
}

// openKTAttempt проверяет, что в попытке ещё можно отвечать, и держит её до конца транзакции. for share: завершение
// (Close) берёт for update, поэтому ответ не запишется в уже проверенную попытку.
func openKTAttempt(ctx context.Context, tx pgx.Tx, sessionID, attemptID string, now time.Time) error {
	var status string
	var deadline time.Time
	err := tx.QueryRow(ctx, `select status, deadline_at from kt_attempts where id = $1 and session_id = $2 for share`,
		attemptID, sessionID).Scan(&status, &deadline)
	switch {
	case isNoRows(err):
		return kt.ErrNotFound
	case err != nil:
		return err
	case status == kt.Finished:
		return kt.ErrFinished
	case status == kt.Expired, !now.Before(deadline):
		return kt.ErrExpired
	}
	return nil
}

func (s *KTStore) SaveAnswer(ctx context.Context, sessionID, attemptID, taskID string, ans kt.Answer, now time.Time) (kt.TaskState, error) {
	t := kt.TaskState{ID: taskID}
	if !uuidRe.MatchString(attemptID) {
		return t, kt.ErrNotFound
	}
	var selected []string // nil — в базе NULL: ответ не меняется
	if ans.Selected != nil {
		selected = append([]string{}, *ans.Selected...)
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := openKTAttempt(ctx, tx, sessionID, attemptID, now); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			update kt_tasks k set selected = coalesce($3::text[], k.selected), flagged = coalesce($4::boolean, k.flagged)
			from questions q
			where k.attempt_id = $1 and q.id = k.question_id and q.ext_id = $2
			returning k.block::text, k.position, cardinality(k.selected) > 0, k.flagged`,
			attemptID, taskID, selected, ans.Flagged).Scan(&t.Block, &t.Position, &t.Answered, &t.Flagged)
		if isNoRows(err) {
			return kt.ErrNotFound
		}
		return err
	})
	return t, err
}

func (s *KTStore) Play(ctx context.Context, sessionID, attemptID, taskID string, maxPlays int, now time.Time) (int, error) {
	if !uuidRe.MatchString(attemptID) {
		return 0, kt.ErrNotFound
	}
	var plays int
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := openKTAttempt(ctx, tx, sessionID, attemptID, now); err != nil {
			return err
		}
		// for update: одновременные нажатия в двух вкладках не дадут лишнего прослушивания
		err := tx.QueryRow(ctx, `
			select k.plays from kt_tasks k join questions q on q.id = k.question_id
			where k.attempt_id = $1 and q.ext_id = $2 and q.listen_text is not null
			for update of k`, attemptID, taskID).Scan(&plays)
		if isNoRows(err) {
			return kt.ErrNotFound
		}
		if err != nil {
			return err
		}
		if plays >= maxPlays {
			return kt.ErrListenLimit
		}
		plays++
		_, err = tx.Exec(ctx, `
			update kt_tasks k set plays = $3 from questions q
			where k.attempt_id = $1 and q.id = k.question_id and q.ext_id = $2`, attemptID, taskID, plays)
		return err
	})
	return plays, err
}

func (s *KTStore) Close(ctx context.Context, sessionID, attemptID string, now time.Time, manual bool, grade kt.Grade) error {
	if !uuidRe.MatchString(attemptID) {
		return kt.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var track, status string
		var started, deadline time.Time
		err := tx.QueryRow(ctx, `
			select track, status, started_at, deadline_at from kt_attempts where id = $1 and session_id = $2 for update`,
			attemptID, sessionID).Scan(&track, &status, &started, &deadline)
		if isNoRows(err) {
			return kt.ErrNotFound
		}
		if err != nil || status != kt.Active {
			return err
		}
		finishedAt := now
		switch {
		case !now.Before(deadline):
			status, finishedAt = kt.Expired, deadline
		case manual:
			status = kt.Finished
		default:
			return nil
		}

		type row struct {
			questionID int64
			kt.Answered
		}
		rows, err := tx.Query(ctx, `
			select k.question_id, k.block::text, k.selected, coalesce(array_agg(o.ext_id) filter (where o.is_correct), '{}')
			from kt_tasks k left join question_options o on o.question_id = k.question_id
			where k.attempt_id = $1
			group by k.question_id, k.block, k.selected`, attemptID)
		if err != nil {
			return err
		}
		tasks, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
			var t row
			err := r.Scan(&t.questionID, &t.Block, &t.Selected, &t.Correct)
			return t, err
		})
		if err != nil {
			return err
		}
		ids, answers := make([]int64, len(tasks)), make([]kt.Answered, len(tasks))
		for i, t := range tasks {
			ids[i], answers[i] = t.questionID, t.Answered
		}
		out := grade(track, answers)
		if _, err := tx.Exec(ctx, `
			update kt_tasks k set points = r.points
			from unnest($2::bigint[], $3::int[]) as r(question_id, points)
			where k.attempt_id = $1 and k.question_id = r.question_id`, attemptID, ids, out.Points); err != nil {
			return err
		}
		// без ответа задание в счётчики и «ошибки» не идёт; неполный балл — ошибка
		var answeredIDs []int64
		var oks []bool
		full := 0
		for i, a := range answers {
			if len(a.Selected) > 0 {
				answeredIDs, oks = append(answeredIDs, ids[i]), append(oks, out.Full[i])
			}
			if out.Full[i] {
				full++
			}
		}
		if _, _, err := recordAnswers(ctx, tx, sessionID, answeredIDs, oks, finishedAt); err != nil {
			return err
		}
		// у просроченной попытки день занятий — день срока, а не запроса, который её закрыл
		reward := rewards.KTFinished(started, finishedAt, len(answeredIDs), full, out.Total, out.Passed)
		if _, _, err := credit(ctx, tx, sessionID, reward); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
			update kt_attempts set status = $2, finished_at = $3, total = $4, passed = $5, xp_awarded = $6 where id = $1`,
			attemptID, status, finishedAt, out.Total, out.Passed, reward.XP); err != nil {
			return err
		}
		// достижения — после записи итога, иначе статистика не увидела бы эту попытку
		unlocks, err := award(ctx, tx, sessionID, finishedAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update kt_attempts set achievements = $2 where id = $1`, attemptID, encodeUnlocks(unlocks))
		return err
	})
}

func (s *KTStore) Scores(ctx context.Context, sessionID, attemptID string) (kt.Scores, error) {
	out := kt.Scores{ByBlock: map[string]int{}, Tasks: map[string]int{}}
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if out.Attempt, err = ktAttempt(ctx, tx, sessionID, attemptID); err != nil {
			return err
		}
		if out.Status == kt.Active {
			return kt.ErrNotFinished
		}
		rows, err := tx.Query(ctx, `
			select block::text, coalesce(sum(points), 0)::int, count(*)::int from kt_tasks where attempt_id = $1 group by block`, out.ID)
		if err != nil {
			return err
		}
		var block string
		var points, tasks int
		if _, err := pgx.ForEachRow(rows, []any{&block, &points, &tasks}, func() error {
			out.ByBlock[block], out.Tasks[block] = points, tasks
			return nil
		}); err != nil {
			return err
		}
		var achievements []byte
		if err := tx.QueryRow(ctx, `select xp_awarded, achievements from kt_attempts where id = $1`, out.ID).
			Scan(&out.XPAwarded, &achievements); err != nil {
			return err
		}
		if out.Achievements, err = decodeUnlocks(achievements); err != nil {
			return err
		}
		var previous int
		err = tx.QueryRow(ctx, `
			select total from kt_attempts
			where session_id = $1 and track = $2 and status <> 'active' and started_at < $3
			order by started_at desc limit 1`, sessionID, out.Track, out.StartedAt).Scan(&previous)
		if isNoRows(err) {
			return nil
		}
		out.Previous = &previous
		return err
	})
	return out, err
}

func (s *KTStore) Review(ctx context.Context, sessionID, attemptID string) ([]kt.ReviewItem, error) {
	var items []kt.ReviewItem
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := ktAttempt(ctx, tx, sessionID, attemptID)
		if err != nil {
			return err
		}
		if a.Status == kt.Active {
			return kt.ErrNotFinished
		}
		rows, err := tx.Query(ctx, `select `+questionCols+`, tq.block::text,
			row_number() over (partition by tq.block order by tq.position)::int, tq.points, q.explanation_md, coalesce(sec.ext_id, '')
			from kt_tasks tq `+questionJoins+`
			left join sections sec on sec.id = q.section_id and sec.retired_at is null
			where tq.attempt_id = $1 order by tq.position`, a.ID)
		if err != nil {
			return err
		}
		items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (kt.ReviewItem, error) {
			var it kt.ReviewItem
			var err error
			it.Question, it.Selected, err = scanQuestion(r, &it.Block, &it.Number, &it.Points, &it.ExplanationMD, &it.SectionID)
			return it, err
		})
		if err != nil {
			return err
		}
		qs := make([]quiz.Question, len(items))
		for i, it := range items {
			qs[i] = it.Question
		}
		correct, err := options(ctx, tx, ktTasks, a.ID, qs)
		if err != nil {
			return err
		}
		for i := range items {
			items[i].Question, items[i].Correct = qs[i], correct[qs[i].ID]
		}
		return nil
	})
	return items, err
}

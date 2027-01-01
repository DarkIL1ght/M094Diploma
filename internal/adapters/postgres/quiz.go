package postgres

import (
	"context"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// QuizStore — quiz.Store: тесты (test_attempts, test_questions) и счётчики ответов (question_progress,
// migrations/00003_learning.sql). Вопросы читаются из контента; выведенные из оборота в новые тесты не попадают,
// а в начатых и завершённых остаются.
type QuizStore struct {
	pool *pgxpool.Pool
}

// NewQuizStore создаёт хранилище тестов поверх пула.
func NewQuizStore(pool *pgxpool.Pool) *QuizStore { return &QuizStore{pool: pool} }

var (
	_ quiz.Store        = (*QuizStore)(nil)
	_ practice.Mistakes = (*QuizStore)(nil)
)

// uuidRe — вид идентификатора теста. Другой строке нечего искать в базе: сразу ErrNotFound, без ошибки приведения типа.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *QuizStore) TopicTitle(ctx context.Context, topicID string) (string, error) {
	var title string
	err := s.pool.QueryRow(ctx, `select title from topics where ext_id = $1 and retired_at is null`, topicID).Scan(&title)
	if isNoRows(err) {
		return "", quiz.ErrNotFound
	}
	return title, err
}

// candidates — действующие вопросы действующих тем с ответами пользователя ($1 — сессия); условие и порядок дописываются.
const candidates = `
	select q.ext_id, coalesce(m.ext_id, ''), q.subject::text, coalesce(t.ext_id, ''), q.kind,
	       coalesce(p.answered, 0)::int, coalesce(p.correct, 0)::int
	from questions q
	left join topics t on t.id = q.topic_id
	left join shared_materials m on m.id = q.shared_material_id
	left join question_progress p on p.question_id = q.id and p.session_id = $1
	where q.retired_at is null and t.retired_at is null and `

// inMistakes — quiz.InMistakes для question_progress p; $2 — quiz.RequiredStreak.
const inMistakes = `p.answered > p.correct and p.correct_streak < $2`

func queryCandidates(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) ([]quiz.Candidate, error) {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (quiz.Candidate, error) {
		var c quiz.Candidate
		err := r.Scan(&c.ID, &c.SharedID, &c.Subject, &c.TopicID, &c.Kind, &c.Answered, &c.Correct)
		return c, err
	})
}

func (s *QuizStore) Candidates(ctx context.Context, sessionID, topicID string) ([]quiz.Candidate, error) {
	return queryCandidates(ctx, s.pool, candidates+`t.ext_id = $2 order by q.id`, sessionID, topicID)
}

func (s *QuizStore) SubjectCandidates(ctx context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error) {
	return queryCandidates(ctx, s.pool, candidates+`q.subject = any($2::text[]) order by q.id`, sessionID, subjects)
}

func (s *QuizStore) MistakeCandidates(ctx context.Context, sessionID string) ([]quiz.Candidate, error) {
	return queryCandidates(ctx, s.pool, candidates+inMistakes+` order by p.last_answered_at, q.id`, sessionID, quiz.RequiredStreak)
}

// Mistakes — practice.Mistakes: те же вопросы, что у MistakeCandidates, с текстом и темой.
func (s *QuizStore) Mistakes(ctx context.Context, sessionID string) ([]practice.Mistake, error) {
	rows, err := s.pool.Query(ctx, `
		select q.ext_id, q.text_md, q.subject::text, coalesce(t.ext_id, ''), coalesce(t.title, ''),
		       p.answered - p.correct, p.correct_streak
		from question_progress p
		join questions q on q.id = p.question_id
		left join topics t on t.id = q.topic_id
		where p.session_id = $1 and q.retired_at is null and t.retired_at is null and `+inMistakes+`
		order by t.position nulls last, t.id, p.last_answered_at desc, q.id`, sessionID, quiz.RequiredStreak)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (practice.Mistake, error) {
		var m practice.Mistake
		err := r.Scan(&m.QuestionID, &m.TextMD, &m.Subject, &m.TopicID, &m.TopicTitle, &m.Mistakes, &m.Streak)
		return m, err
	})
}

func (s *QuizStore) ActiveID(ctx context.Context, sessionID, mode, topicID string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		select a.id::text from test_attempts a
		left join topics t on t.id = a.topic_id
		where a.session_id = $1 and a.mode = $2 and a.status = 'active' and coalesce(t.ext_id, '') = $3`,
		sessionID, mode, topicID).Scan(&id)
	if isNoRows(err) {
		return "", nil
	}
	return id, err
}

func (s *QuizStore) Create(ctx context.Context, sessionID string, a quiz.NewAttempt) (string, bool, error) {
	var id string
	created := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// конфликт по частичному индексу «один незавершённый тест режима и темы»: тест начали в соседней вкладке
		err := tx.QueryRow(ctx, `
			insert into test_attempts (session_id, mode, topic_id, title, started_at)
			select $1, $2, (select id from topics where ext_id = nullif($3, '')), $4, $5
			on conflict (session_id, mode, topic_id) where status = 'active' do nothing
			returning id::text`, sessionID, a.Mode, a.TopicID, a.Title, a.StartedAt).Scan(&id)
		if isNoRows(err) {
			return nil
		}
		if err != nil {
			return err
		}
		created = true
		// вопрос могли вывести из оборота между подбором и вставкой — в новый тест он не попадает
		tag, err := tx.Exec(ctx, `
			insert into test_questions (attempt_id, position, question_id)
			select $1::uuid, k.pos, q.id
			from unnest($2::text[]) with ordinality as k(ext_id, pos)
			join questions q on q.ext_id = k.ext_id and q.retired_at is null`, id, a.QuestionIDs)
		if err == nil && tag.RowsAffected() == 0 {
			return quiz.ErrNoQuestions // пустой тест не сохраняем: откат вместе со строкой test_attempts
		}
		return err
	})
	if err != nil {
		return "", false, err
	}
	if created {
		return id, true, nil
	}
	// тест создали одновременно с нами — отдаём его
	id, err = s.ActiveID(ctx, sessionID, a.Mode, a.TopicID)
	return id, false, err
}

// questionCols — вопрос теста или задание КТ; соединяется с test_questions или kt_tasks tq и questions q.
const questionCols = `
	q.ext_id, q.subject::text, coalesce(t.ext_id, ''), q.kind, q.text_md,
	coalesce(q.code_lang, ''), coalesce(q.code_source, ''),
	coalesce(m.ext_id, ''), coalesce(m.body_md, ''),
	coalesce(q.listen_text, ''), coalesce(q.listen_lang, ''),
	tq.selected`

const questionJoins = `
	join questions q on q.id = tq.question_id
	left join topics t on t.id = q.topic_id
	left join shared_materials m on m.id = q.shared_material_id`

func scanQuestion(r pgx.Row, extra ...any) (quiz.Question, []string, error) {
	var q quiz.Question
	var selected []string
	dest := append([]any{&q.ID, &q.Subject, &q.TopicID, &q.Kind, &q.TextMD, &q.CodeLang, &q.CodeSource,
		&q.SharedID, &q.SharedBodyMD, &q.ListenText, &q.ListenLang, &selected}, extra...)
	err := r.Scan(dest...)
	return q, selected, err
}

// header читает тест сессии; ErrNotFound — нет такого или он чужой.
func header(ctx context.Context, db pgx.Tx, sessionID, attemptID string) (quiz.Attempt, error) {
	var a quiz.Attempt
	if !uuidRe.MatchString(attemptID) {
		return a, quiz.ErrNotFound
	}
	err := db.QueryRow(ctx, `
		select id::text, mode, title, status, started_at from test_attempts where id = $1 and session_id = $2`,
		attemptID, sessionID).Scan(&a.ID, &a.Mode, &a.Title, &a.Status, &a.StartedAt)
	if isNoRows(err) {
		return a, quiz.ErrNotFound
	}
	if err != nil {
		return a, err
	}
	a.StartedAt = a.StartedAt.UTC()
	return a, nil
}

// Таблицы заданий: у обеих есть attempt_id, position, question_id и selected.
const (
	testQuestions = "test_questions"
	ktTasks       = "kt_tasks"
)

// options дописывает к вопросам попытки варианты по порядку; возвращает верные варианты по вопросу.
// table — testQuestions или ktTasks.
func options(ctx context.Context, db pgx.Tx, table, attemptID string, qs []quiz.Question) (map[string][]string, error) {
	rows, err := db.Query(ctx, `
		select q.ext_id, o.ext_id, o.text_md, o.is_correct
		from `+table+` tq
		join questions q on q.id = tq.question_id
		join question_options o on o.question_id = q.id
		where tq.attempt_id = $1
		order by tq.position, o.position`, attemptID)
	if err != nil {
		return nil, err
	}
	at := make(map[string]int, len(qs))
	for i, q := range qs {
		at[q.ID] = i
	}
	correct := map[string][]string{}
	var qid string
	var o quiz.Option
	var ok bool
	_, err = pgx.ForEachRow(rows, []any{&qid, &o.ID, &o.TextMD, &ok}, func() error {
		qs[at[qid]].Options = append(qs[at[qid]].Options, o)
		if ok {
			correct[qid] = append(correct[qid], o.ID)
		}
		return nil
	})
	return correct, err
}

// readOnly выполняет f в транзакции только для чтения: тест и его варианты читаются из одного снимка
// (REPEATABLE READ), даже если seed перезагружают в это же время.
func readOnly(ctx context.Context, pool *pgxpool.Pool, f func(pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, f)
}

func (s *QuizStore) Attempt(ctx context.Context, sessionID, attemptID string) (quiz.Attempt, error) {
	var a quiz.Attempt
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if a, err = header(ctx, tx, sessionID, attemptID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `select `+questionCols+` from test_questions tq `+questionJoins+`
			where tq.attempt_id = $1 order by tq.position`, a.ID)
		if err != nil {
			return err
		}
		a.Answers = map[string][]string{}
		for rows.Next() {
			q, selected, err := scanQuestion(rows)
			if err != nil {
				return err
			}
			a.Questions = append(a.Questions, q)
			if len(selected) > 0 {
				a.Answers[q.ID] = selected
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		_, err = options(ctx, tx, testQuestions, a.ID, a.Questions)
		return err
	})
	return a, err
}

// AnswerTarget читает статус теста и один вопрос с вариантами одним запросом, без остальных вопросов теста.
func (s *QuizStore) AnswerTarget(ctx context.Context, sessionID, attemptID, questionID string) (quiz.AnswerTarget, error) {
	var t quiz.AnswerTarget
	if !uuidRe.MatchString(attemptID) {
		return t, quiz.ErrNotFound
	}
	var status string
	var kind *string // null — такого вопроса в тесте нет
	err := s.pool.QueryRow(ctx, `
		select a.status, q.kind, coalesce(array_agg(o.ext_id order by o.position) filter (where o.ext_id is not null), '{}')
		from test_attempts a
		left join (test_questions tq join questions q on q.id = tq.question_id and q.ext_id = $3)
		       on tq.attempt_id = a.id
		left join question_options o on o.question_id = q.id
		where a.id = $1 and a.session_id = $2
		group by a.status, q.kind`, attemptID, sessionID, questionID).Scan(&status, &kind, &t.OptionIDs)
	if isNoRows(err) {
		return t, quiz.ErrNotFound
	}
	if err != nil {
		return t, err
	}
	if status != quiz.Active {
		return quiz.AnswerTarget{}, quiz.ErrFinished
	}
	if kind == nil {
		return quiz.AnswerTarget{}, quiz.ErrNotFound
	}
	t.Kind = *kind
	return t, nil
}

func (s *QuizStore) SaveAnswer(ctx context.Context, sessionID, attemptID, questionID string, selected []string) error {
	if selected == nil {
		selected = []string{}
	}
	if !uuidRe.MatchString(attemptID) {
		return quiz.ErrNotFound
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// for share: завершение (Finish) держит for update, поэтому ответ не запишется в уже проверенный тест
		var status string
		err := tx.QueryRow(ctx, `select status from test_attempts where id = $1 and session_id = $2 for share`,
			attemptID, sessionID).Scan(&status)
		if isNoRows(err) {
			return quiz.ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != quiz.Active {
			return quiz.ErrFinished
		}
		tag, err := tx.Exec(ctx, `
			update test_questions tq set selected = $3
			from questions q
			where tq.attempt_id = $1 and q.id = tq.question_id and q.ext_id = $2`, attemptID, questionID, selected)
		if err == nil && tag.RowsAffected() == 0 {
			return quiz.ErrNotFound
		}
		return err
	})
}

func (s *QuizStore) Finish(ctx context.Context, sessionID, attemptID string, now time.Time) (quiz.Result, error) {
	var res quiz.Result
	if !uuidRe.MatchString(attemptID) {
		return res, quiz.ErrNotFound
	}
	now = now.Truncate(time.Microsecond) // точность timestamptz: итог сразу и при повторном вызове совпадает
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status string
		var finishedAt *time.Time
		var correct, xp, added *int
		var achievements []byte
		err := tx.QueryRow(ctx, `
			select a.id::text, a.status, a.started_at, a.finished_at, a.correct, a.xp_awarded, a.mistakes_added,
			       a.xp_before, a.xp_after, a.achievements,
			       (select count(*) from test_questions where attempt_id = a.id)::int
			from test_attempts a where a.id = $1 and a.session_id = $2
			for update`, attemptID, sessionID).
			Scan(&res.AttemptID, &status, &res.StartedAt, &finishedAt, &correct, &xp, &added, &res.XPBefore, &res.XPAfter,
				&achievements, &res.Total)
		if isNoRows(err) {
			return quiz.ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == quiz.Finished {
			res.FinishedAt, res.Correct, res.XPAwarded, res.MistakesAdded = *finishedAt, *correct, *xp, *added
			res.Achievements, err = decodeUnlocks(achievements)
			return err
		}

		// проверка: выбраны ровно верные варианты (quiz.Correct)
		rows, err := tx.Query(ctx, `
			select tq.question_id, tq.selected,
			       coalesce(array_agg(o.ext_id) filter (where o.is_correct), '{}')
			from test_questions tq
			left join question_options o on o.question_id = tq.question_id
			where tq.attempt_id = $1
			group by tq.question_id, tq.selected`, attemptID)
		if err != nil {
			return err
		}
		var ids, answeredIDs []int64
		var oks, answeredOKs []bool
		var qid int64
		var selected, right []string
		_, err = pgx.ForEachRow(rows, []any{&qid, &selected, &right}, func() error {
			ok := quiz.Correct(selected, right)
			ids, oks = append(ids, qid), append(oks, ok)
			if ok {
				res.Correct++
			}
			// без ответа вопрос в итоге неверный, но в счётчики и «ошибки» не идёт: на него не отвечали
			if len(selected) > 0 {
				answeredIDs, answeredOKs = append(answeredIDs, qid), append(answeredOKs, ok)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			update test_questions tq set is_correct = r.ok
			from unnest($2::bigint[], $3::boolean[]) as r(question_id, ok)
			where tq.attempt_id = $1 and tq.question_id = r.question_id`, attemptID, ids, oks); err != nil {
			return err
		}
		var firstCorrect int
		res.MistakesAdded, firstCorrect, err = recordAnswers(ctx, tx, sessionID, answeredIDs, answeredOKs, now)
		if err != nil {
			return err
		}
		res.FinishedAt = now
		// XP — в той же транзакции: завершение под блокировкой теста проходит один раз, значит, и начисление одно
		reward := rewards.TestFinished(res.StartedAt, now, len(answeredIDs), res.Correct, firstCorrect, res.Total)
		res.XPAwarded = reward.XP
		if res.XPBefore, res.XPAfter, err = credit(ctx, tx, sessionID, reward); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `
			update test_attempts set status = 'finished', finished_at = $2, correct = $3, xp_awarded = $4, mistakes_added = $5,
			    xp_before = $6, xp_after = $7
			where id = $1`, attemptID, now, res.Correct, res.XPAwarded, res.MistakesAdded, res.XPBefore, res.XPAfter); err != nil {
			return err
		}
		// достижения — после записи итога: иначе статистика не увидела бы этот тест
		if res.Achievements, err = award(ctx, tx, sessionID, now); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `update test_attempts set achievements = $2 where id = $1`, attemptID, encodeUnlocks(res.Achievements))
		return err
	})
	res.StartedAt, res.FinishedAt = res.StartedAt.UTC(), res.FinishedAt.UTC()
	return res, err
}

// recordAnswers пополняет счётчики ответов question_progress — общие для тестов и пробного КТ. added — вопросы, которых
// не было в «ошибках», а теперь есть (quiz.InMistakes). firstCorrect — вопросы, на которые сейчас впервые ответили
// верно: только за них тест даёт XP. Строки берутся по порядку question_id, чтобы одновременные завершения теста и КТ
// с общими вопросами не заблокировали друг друга.
func recordAnswers(ctx context.Context, tx pgx.Tx, sessionID string, ids []int64, oks []bool, now time.Time) (added, firstCorrect int, err error) {
	err = tx.QueryRow(ctx, `
		with old as (
		    select question_id, answered, correct, correct_streak from question_progress
		    where session_id = $1 and question_id = any($2::bigint[])
		), up as (
		    insert into question_progress as p (session_id, question_id, answered, correct, correct_streak, last_answered_at)
		    select $1, r.question_id, 1, r.ok::int, r.ok::int, $4
		    from unnest($2::bigint[], $3::boolean[]) as r(question_id, ok)
		    order by r.question_id
		    on conflict (session_id, question_id) do update set
		        answered = p.answered + 1,
		        correct = p.correct + excluded.correct,
		        correct_streak = case when excluded.correct = 1 then p.correct_streak + 1 else 0 end,
		        last_answered_at = excluded.last_answered_at
		    returning p.question_id, p.answered, p.correct, p.correct_streak
		)
		select count(*) filter (where up.answered > up.correct and up.correct_streak < $5
		                          and not coalesce(old.answered > old.correct and old.correct_streak < $5, false))::int,
		       count(*) filter (where up.correct = 1 and coalesce(old.correct, 0) = 0)::int
		from up left join old using (question_id)`,
		sessionID, ids, oks, now, quiz.RequiredStreak).Scan(&added, &firstCorrect)
	return added, firstCorrect, err
}

func (s *QuizStore) Review(ctx context.Context, sessionID, attemptID string) ([]quiz.ReviewItem, error) {
	var items []quiz.ReviewItem
	err := readOnly(ctx, s.pool, func(tx pgx.Tx) error {
		a, err := header(ctx, tx, sessionID, attemptID)
		if err != nil {
			return err
		}
		if a.Status != quiz.Finished {
			return quiz.ErrNotFinished
		}
		rows, err := tx.Query(ctx, `select `+questionCols+`, tq.position, tq.is_correct, q.explanation_md,
			coalesce(sec.ext_id, '')
			from test_questions tq `+questionJoins+`
			left join sections sec on sec.id = q.section_id and sec.retired_at is null
			where tq.attempt_id = $1 order by tq.position`, a.ID)
		if err != nil {
			return err
		}
		var qs []quiz.Question
		for rows.Next() {
			var it quiz.ReviewItem
			q, selected, err := scanQuestion(rows, &it.Number, &it.IsCorrect, &it.ExplanationMD, &it.SectionID)
			if err != nil {
				return err
			}
			it.Selected = selected
			items = append(items, it)
			qs = append(qs, q)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		correct, err := options(ctx, tx, testQuestions, a.ID, qs)
		if err != nil {
			return err
		}
		for i := range items {
			items[i].Question = qs[i]
			items[i].Correct = correct[qs[i].ID]
			if items[i].Correct == nil {
				items[i].Correct = []string{}
			}
		}
		return nil
	})
	return items, err
}

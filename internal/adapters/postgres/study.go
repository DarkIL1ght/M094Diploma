package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// StudyStore — study.Store: чтение контента (migrations/00002_content.sql) и прогресса — отметок «Изучено»
// (section_marks) и счётчиков ответов (question_progress, migrations/00003_learning.sql). Выведенные из оборота
// темы, разделы и вопросы не отдаются и в прогресс не входят.
type StudyStore struct {
	pool *pgxpool.Pool
}

// NewStudyStore создаёт хранилище «Учёбы» поверх пула.
func NewStudyStore(pool *pgxpool.Pool) *StudyStore { return &StudyStore{pool: pool} }

var _ study.Store = (*StudyStore)(nil)

// topicRows — темы с прогрессом; $1 — сессия, условие отбора дописывается к where.
const topicRows = `
select t.ext_id, t.subject, t.title, t.position,
       count(s.id)::int,
       count(s.id) filter (where m.studied)::int,
       coalesce(p.answered, 0)::int,
       coalesce(p.correct, 0)::int
from topics t
left join sections s on s.topic_id = t.id and s.retired_at is null
left join section_marks m on m.section_id = s.id and m.session_id = $1
left join lateral (
    select sum(qp.answered) as answered, sum(qp.correct) as correct
    from questions q
    join question_progress qp on qp.question_id = q.id and qp.session_id = $1
    where q.topic_id = t.id and q.retired_at is null
) p on true
where t.retired_at is null and `

const topicGroup = `
group by t.id, p.answered, p.correct
order by t.subject, t.position`

func scanTopic(row pgx.Row) (study.TopicRow, error) {
	var r study.TopicRow
	err := row.Scan(&r.ID, &r.Subject, &r.Title, &r.Position, &r.SectionsTotal, &r.SectionsDone,
		&r.Answers.Answered, &r.Answers.Correct)
	return r, err
}

func (s *StudyStore) Topics(ctx context.Context, sessionID, subject string) ([]study.TopicRow, error) {
	rows, err := s.pool.Query(ctx, topicRows+`($2::text = '' or t.subject = $2::text)`+topicGroup, sessionID, subject)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (study.TopicRow, error) { return scanTopic(r) })
}

func (s *StudyStore) Topic(ctx context.Context, sessionID, topicID string) (study.TopicRow, error) {
	r, err := scanTopic(s.pool.QueryRow(ctx, topicRows+`t.ext_id = $2`+topicGroup, sessionID, topicID))
	if isNoRows(err) {
		return study.TopicRow{}, study.ErrNotFound
	}
	return r, err
}

func (s *StudyStore) SubjectAnswers(ctx context.Context, sessionID string) (map[string]study.Answers, error) {
	rows, err := s.pool.Query(ctx, `
		select q.subject, sum(qp.answered)::int, sum(qp.correct)::int
		from question_progress qp
		join questions q on q.id = qp.question_id
		where qp.session_id = $1 and q.retired_at is null
		group by q.subject`, sessionID)
	if err != nil {
		return nil, err
	}
	out := map[string]study.Answers{}
	var subject string
	var a study.Answers
	_, err = pgx.ForEachRow(rows, []any{&subject, &a.Answered, &a.Correct}, func() error {
		out[subject] = a
		return nil
	})
	return out, err
}

// Sections отдаёт пустой список и для темы, которой нет: тема проверяется отдельно (Topic, Section).
func (s *StudyStore) Sections(ctx context.Context, sessionID, topicID string) ([]study.SectionRef, error) {
	rows, err := s.pool.Query(ctx, `
		select s.ext_id, s.title, s.position, coalesce(m.studied, false)
		from sections s
		join topics t on t.id = s.topic_id
		left join section_marks m on m.section_id = s.id and m.session_id = $1
		where t.ext_id = $2 and s.retired_at is null and t.retired_at is null
		order by s.position`, sessionID, topicID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (study.SectionRef, error) {
		var ref study.SectionRef
		err := r.Scan(&ref.ID, &ref.Title, &ref.Position, &ref.Studied)
		return ref, err
	})
}

func (s *StudyStore) Section(ctx context.Context, sessionID, sectionID string) (study.SectionRow, error) {
	var r study.SectionRow
	err := s.pool.QueryRow(ctx, `
		select s.ext_id, t.ext_id, t.subject, s.title, s.position, s.body_md, coalesce(m.studied, false)
		from sections s
		join topics t on t.id = s.topic_id
		left join section_marks m on m.section_id = s.id and m.session_id = $1
		where s.ext_id = $2 and s.retired_at is null and t.retired_at is null`, sessionID, sectionID).
		Scan(&r.ID, &r.TopicID, &r.Subject, &r.Title, &r.Position, &r.BodyMD, &r.Studied)
	if isNoRows(err) {
		return study.SectionRow{}, study.ErrNotFound
	}
	return r, err
}

// MarkStudied: строка section_marks появляется при первой отметке и остаётся после снятия — по ней видно,
// что XP за раздел уже начислен. Одновременные первые отметки не дадут два начисления: вставит строку один запрос.
// XP начисляется в той же транзакции: сбой не оставит отметку без награды.
func (s *StudyStore) MarkStudied(ctx context.Context, sessionID, sectionID string, studied bool, now time.Time) (int, error) {
	var id int64
	var runes int
	err := s.pool.QueryRow(ctx, `
		select s.id, char_length(s.body_md) from sections s join topics t on t.id = s.topic_id
		where s.ext_id = $1 and s.retired_at is null and t.retired_at is null`, sectionID).Scan(&id, &runes)
	if isNoRows(err) {
		return 0, study.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if !studied {
		_, err := s.pool.Exec(ctx, `
			update section_marks set studied = false, updated_at = $3
			where session_id = $1 and section_id = $2 and studied`, sessionID, id, now)
		return 0, err
	}
	xp := 0
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Вставка — первая отметка. Строка уже есть: снятая отметка ставится снова, уже стоящая не трогается
		// (тогда returning пуст). xmax = 0 — строка вставлена, а не обновлена.
		var inserted bool
		err := tx.QueryRow(ctx, `
			insert into section_marks (session_id, section_id, studied, first_studied_at, updated_at)
			values ($1, $2, true, $3, $3)
			on conflict (session_id, section_id) do update set studied = true, updated_at = excluded.updated_at
				where not section_marks.studied
			returning xmax = 0`, sessionID, id, now).Scan(&inserted)
		if isNoRows(err) {
			return nil
		}
		if err != nil || !inserted {
			return err
		}
		reward := rewards.SectionStudied(now, runes)
		xp = reward.XP
		if _, _, err = credit(ctx, tx, sessionID, reward); err != nil {
			return err
		}
		_, err = award(ctx, tx, sessionID, now)
		return err
	})
	if err != nil {
		return 0, err
	}
	return xp, nil
}

func (s *StudyStore) SearchDocs(ctx context.Context) ([]study.Doc, error) {
	rows, err := s.pool.Query(ctx, `
		select s.ext_id, s.title, s.body_md, t.ext_id, t.title, t.subject
		from sections s
		join topics t on t.id = s.topic_id
		where s.retired_at is null and t.retired_at is null
		order by t.subject, t.position, s.position`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (study.Doc, error) {
		var d study.Doc
		err := r.Scan(&d.SectionID, &d.Title, &d.BodyMD, &d.TopicID, &d.TopicTitle, &d.Subject)
		return d, err
	})
}

// ContentVersion — отпечаток действующих разделов и их тем: sum_hash меняется вместе с текстом и названием.
func (s *StudyStore) ContentVersion(ctx context.Context) (string, error) {
	var v string
	err := s.pool.QueryRow(ctx, `
		select coalesce(md5(string_agg(s.sum_hash || t.sum_hash, ',' order by s.id)), '')
		from sections s
		join topics t on t.id = s.topic_id
		where s.retired_at is null and t.retired_at is null`).Scan(&v)
	return v, err
}

// Package study — сценарии раздела «Учёба» (B-05): предметы и темы с прогрессом, урок с оглавлением,
// отметка «Изучено» и поиск по разделам (Ctrl+K). Контент пишет загрузчик seed (internal/app/content),
// здесь он только читается; прогресс пользователя — отметки разделов и счётчики ответов question_progress (B-06).
package study

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
)

// Пороги точности. Те же числа отдаёт «карта дыр» (GET /api/practice/gaps, B-07): weak_threshold и min_answers.
const (
	MinAnswers    = 5   // меньше ответов — точность не показывается (null): по двум-трём ответам судить рано
	WeakThreshold = 0.5 // точность ниже — тема «дыра»
)

// ErrNotFound — нет такого предмета, темы или раздела (или они выведены из оборота).
var ErrNotFound = errors.New("не найдено")

// Названия предметов — как блоки в content/exam_config.json.
var subjectTitles = map[string]string{
	"english":    "Иностранный язык",
	"tgo":        "ТГО",
	"algorithms": "Алгоритмы и структуры данных",
	"databases":  "Базы данных",
}

// SubjectTitle — название предмета; "" — такого предмета нет.
func SubjectTitle(id string) string { return subjectTitles[id] }

// Status — состояние темы в списке тем.
type Status string

const (
	NotStarted Status = "not_started"
	InProgress Status = "in_progress"
	Done       Status = "done"
	Gap        Status = "gap" // ответов достаточно, а точность ниже WeakThreshold
)

// Answers — сколько раз пользователь отвечал на вопросы и сколько раз верно.
type Answers struct {
	Answered, Correct int
}

// Accuracy — доля верных ответов; nil, пока ответов меньше MinAnswers.
func (a Answers) Accuracy() *float64 {
	if a.Answered < MinAnswers {
		return nil
	}
	v := float64(a.Correct) / float64(a.Answered)
	return &v
}

// Weak — слабая тема («дыра»): ответов достаточно, а точность ниже WeakThreshold. Правило одно для списка тем, «карты дыр»
// и weak_bias смешанного теста; ответы везде берутся только по действующим вопросам.
func (a Answers) Weak() bool {
	acc := a.Accuracy()
	return acc != nil && *acc < WeakThreshold
}

// TopicRow — тема с прогрессом пользователя, как её отдаёт хранилище. ID — ext_id.
type TopicRow struct {
	ID, Subject, Title          string
	Position                    int
	SectionsTotal, SectionsDone int
	Answers                     Answers // по действующим вопросам темы
}

// SectionRef — раздел в оглавлении темы.
type SectionRef struct {
	ID, Title string
	Position  int
	Studied   bool
}

// SectionRow — раздел (урок) с текстом.
type SectionRow struct {
	ID, TopicID, Subject, Title string
	Position                    int
	BodyMD                      string
	Studied                     bool
}

// Doc — раздел для поискового индекса.
type Doc struct {
	SectionID, Title, BodyMD, TopicID, TopicTitle, Subject string
}

// Store — чтение контента и прогресса. Выведенные из оборота темы, разделы и вопросы не отдаются.
// Идентификаторы — ext_id; отсутствующая тема или раздел — ErrNotFound.
type Store interface {
	// Topics — темы предмета по порядку; subject "" — темы всех предметов.
	Topics(ctx context.Context, sessionID, subject string) ([]TopicRow, error)
	Topic(ctx context.Context, sessionID, topicID string) (TopicRow, error)
	// SubjectAnswers — ответы по предметам, включая вопросы без темы (английский, ТГО).
	SubjectAnswers(ctx context.Context, sessionID string) (map[string]Answers, error)
	// Sections — разделы темы по порядку с отметками пользователя.
	Sections(ctx context.Context, sessionID, topicID string) ([]SectionRef, error)
	Section(ctx context.Context, sessionID, sectionID string) (SectionRow, error)
	// MarkStudied ставит или снимает отметку. first — отметка поставлена впервые (за неё начисляется XP);
	// после снятия отметки повторная уже не первая.
	MarkStudied(ctx context.Context, sessionID, sectionID string, studied bool, now time.Time) (first bool, err error)
	// SearchDocs — все действующие разделы для поиска.
	SearchDocs(ctx context.Context) ([]Doc, error)
	// ContentVersion меняется, когда меняется что-то из того, что отдаёт SearchDocs.
	ContentVersion(ctx context.Context) (string, error)
}

// Rewards — начисление XP за учёбу. Сама геймификация (уровни, серия, цель дня) — B-09;
// до неё работает NoRewards.
type Rewards interface {
	// SectionStudied вызывается один раз на раздел — при первой отметке «Изучено» — и возвращает начисленный XP.
	SectionStudied(ctx context.Context, sessionID string, now time.Time) (xp int, err error)
}

// NoRewards ничего не начисляет.
type NoRewards struct{}

func (NoRewards) SectionStudied(context.Context, string, time.Time) (int, error) { return 0, nil }

// Service — сценарии «Учёбы».
type Service struct {
	store   Store
	rewards Rewards
	now     func() time.Time

	// поисковый индекс строится при первом поиске и перестраивается, когда меняется контент
	// (seed загружает отдельная команда, пока сервер работает); версия проверяется не чаще refreshEvery
	mu        sync.Mutex
	idx       *index
	idxVer    string
	idxCheck  time.Time
	refreshAt time.Duration
}

const refreshEvery = time.Minute

// New создаёт сервис. rewards nil — XP не начисляется.
func New(store Store, rewards Rewards) *Service {
	if rewards == nil {
		rewards = NoRewards{}
	}
	return &Service{store: store, rewards: rewards, now: time.Now, refreshAt: refreshEvery}
}

// Subject — предмет на главной и в «Учёбе».
type Subject struct {
	ID, Title               string
	TopicsTotal, TopicsDone int
	Accuracy                *float64
}

// Topic — тема в списке тем.
type Topic struct {
	TopicRow
	Status   Status
	Accuracy *float64
}

// TopicDetail — тема с разделами. ContinueSectionID — первый неизученный раздел, "" — всё изучено.
type TopicDetail struct {
	Topic
	Sections          []SectionRef
	ContinueSectionID string
}

// Section — урок: текст, оглавление темы и соседние разделы ("" — соседа нет).
type Section struct {
	SectionRow
	PrevID, NextID string
	TOC            []SectionRef
}

// Subjects — четыре предмета в порядке КТ, даже если контента по предмету ещё нет.
func (s *Service) Subjects(ctx context.Context, sessionID string) ([]Subject, error) {
	rows, err := s.store.Topics(ctx, sessionID, "")
	if err != nil {
		return nil, err
	}
	answers, err := s.store.SubjectAnswers(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	total, done := map[string]int{}, map[string]int{}
	for _, r := range rows {
		total[r.Subject]++
		if status(r) == Done {
			done[r.Subject]++
		}
	}
	out := make([]Subject, 0, len(content.Subjects))
	for _, id := range content.Subjects {
		out = append(out, Subject{ID: id, Title: subjectTitles[id], Accuracy: answers[id].Accuracy(),
			TopicsTotal: total[id], TopicsDone: done[id]})
	}
	return out, nil
}

// Topics — темы предмета по порядку. Неизвестный предмет — ErrNotFound.
func (s *Service) Topics(ctx context.Context, sessionID, subject string) ([]Topic, error) {
	if !slices.Contains(content.Subjects, subject) {
		return nil, ErrNotFound
	}
	rows, err := s.store.Topics(ctx, sessionID, subject)
	if err != nil {
		return nil, err
	}
	out := make([]Topic, len(rows))
	for i, r := range rows {
		out[i] = newTopic(r)
	}
	return out, nil
}

// Topic — тема с разделами и разделом для кнопки «Продолжить».
func (s *Service) Topic(ctx context.Context, sessionID, topicID string) (TopicDetail, error) {
	row, err := s.store.Topic(ctx, sessionID, topicID)
	if err != nil {
		return TopicDetail{}, err
	}
	sections, err := s.store.Sections(ctx, sessionID, topicID)
	if err != nil {
		return TopicDetail{}, err
	}
	d := TopicDetail{Topic: newTopic(row), Sections: sections}
	for _, sec := range sections {
		if !sec.Studied {
			d.ContinueSectionID = sec.ID
			break
		}
	}
	return d, nil
}

// Section — урок с оглавлением темы и соседними разделами.
func (s *Service) Section(ctx context.Context, sessionID, sectionID string) (Section, error) {
	row, err := s.store.Section(ctx, sessionID, sectionID)
	if err != nil {
		return Section{}, err
	}
	toc, err := s.store.Sections(ctx, sessionID, row.TopicID)
	if err != nil {
		return Section{}, err
	}
	sec := Section{SectionRow: row, TOC: toc}
	for i, r := range toc {
		if r.ID != row.ID {
			continue
		}
		if i > 0 {
			sec.PrevID = toc[i-1].ID
		}
		if i+1 < len(toc) {
			sec.NextID = toc[i+1].ID
		}
	}
	return sec, nil
}

// MarkStudied ставит или снимает отметку «Изучено». Повторный вызов ничего не меняет;
// XP начисляется только за первую отметку раздела.
func (s *Service) MarkStudied(ctx context.Context, sessionID, sectionID string, studied bool) (xp int, err error) {
	now := s.now()
	first, err := s.store.MarkStudied(ctx, sessionID, sectionID, studied, now)
	if err != nil || !first {
		return 0, err
	}
	return s.rewards.SectionStudied(ctx, sessionID, now)
}

// Search ищет разделы по названию и тексту; результаты — по убыванию релевантности, не больше limit.
func (s *Service) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	idx, err := s.index(ctx)
	if err != nil {
		return nil, err
	}
	return idx.search(query, limit), nil
}

// index возвращает поисковый индекс, при необходимости перестраивая его. Если база недоступна,
// а индекс уже есть, поиск работает по нему: контент меняется редко.
//
// Время проверки сдвигается и при ошибке: иначе, пока база лежит, каждый поиск шёл бы в неё и ждал таймаута под mu,
// и все поиски вставали бы в очередь. Следующая попытка — не раньше чем через refreshAt. Пока индекса нет вовсе,
// искать не по чему, поэтому база спрашивается при каждом поиске.
func (s *Service) index(ctx context.Context) (*index, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.idx != nil && now.Sub(s.idxCheck) < s.refreshAt {
		return s.idx, nil
	}
	ver, err := s.store.ContentVersion(ctx)
	if err == nil && (s.idx == nil || ver != s.idxVer) {
		var docs []Doc
		if docs, err = s.store.SearchDocs(ctx); err == nil {
			s.idx, s.idxVer = newIndex(docs), ver
		}
	}
	if s.idx == nil {
		return nil, err
	}
	s.idxCheck = now
	return s.idx, nil
}

func newTopic(r TopicRow) Topic {
	return Topic{TopicRow: r, Status: status(r), Accuracy: r.Answers.Accuracy()}
}

// status: «дыра» важнее «изучено» — тему, прочитанную целиком, но решаемую плохо, надо показать.
func status(r TopicRow) Status {
	if r.Answers.Weak() {
		return Gap
	}
	switch {
	case r.SectionsTotal > 0 && r.SectionsDone == r.SectionsTotal:
		return Done
	case r.SectionsDone > 0 || r.Answers.Answered > 0:
		return InProgress
	default:
		return NotStarted
	}
}

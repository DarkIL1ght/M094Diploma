// Package studytest — study.Store в памяти для тестов сервиса и HTTP-слоя без базы.
package studytest

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// Topic и Section — контент, как его загрузил бы seed. ID — ext_id.
type Topic struct {
	ID, Subject, Title string
	Position           int
}

type Section struct {
	ID, TopicID, Title string
	Position           int
	BodyMD             string
}

// Store — контент и прогресс в памяти. Поля контента заполняют до первого вызова; Err, если задан,
// возвращает каждый метод — так проверяются ошибки хранилища.
type Store struct {
	TopicList   []Topic
	SectionList []Section
	Version     string
	Err         error

	mu      sync.Mutex
	marks   map[string]map[string]bool // сессия → раздел → изучен (есть ключ — отметку ставили)
	answers map[string]map[string]study.Answers
	loose   map[string]map[string]study.Answers // ответы на вопросы без темы: сессия → предмет
	Calls   map[string]int                      // сколько раз вызван метод

	// LastSession — сессия последнего вызова: HTTP-тест знает только cookie, а ответы пишутся по сессии.
	LastSession string
}

var _ study.Store = (*Store)(nil)

// New — хранилище с контентом.
func New(topics []Topic, sections []Section) *Store {
	return &Store{TopicList: topics, SectionList: sections, Version: "v1"}
}

// AddAnswers добавляет ответы на вопросы темы.
func (s *Store) AddAnswers(sessionID, topicID string, answered, correct int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	add(&s.answers, sessionID, topicID, answered, correct)
}

// AddLooseAnswers добавляет ответы на вопросы предмета без темы.
func (s *Store) AddLooseAnswers(sessionID, subject string, answered, correct int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	add(&s.loose, sessionID, subject, answered, correct)
}

func add(m *map[string]map[string]study.Answers, sessionID, key string, answered, correct int) {
	if *m == nil {
		*m = map[string]map[string]study.Answers{}
	}
	if (*m)[sessionID] == nil {
		(*m)[sessionID] = map[string]study.Answers{}
	}
	a := (*m)[sessionID][key]
	a.Answered += answered
	a.Correct += correct
	(*m)[sessionID][key] = a
}

func (s *Store) call(name string) error {
	if s.Calls == nil {
		s.Calls = map[string]int{}
	}
	s.Calls[name]++
	return s.Err
}

func (s *Store) Topics(_ context.Context, sessionID, subject string) ([]study.TopicRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("Topics"); err != nil {
		return nil, err
	}
	out := []study.TopicRow{}
	for _, t := range s.sortedTopics() {
		if subject == "" || t.Subject == subject {
			out = append(out, s.row(sessionID, t))
		}
	}
	return out, nil
}

func (s *Store) Topic(_ context.Context, sessionID, topicID string) (study.TopicRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("Topic"); err != nil {
		return study.TopicRow{}, err
	}
	for _, t := range s.TopicList {
		if t.ID == topicID {
			return s.row(sessionID, t), nil
		}
	}
	return study.TopicRow{}, study.ErrNotFound
}

func (s *Store) SubjectAnswers(_ context.Context, sessionID string) (map[string]study.Answers, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("SubjectAnswers"); err != nil {
		return nil, err
	}
	out := map[string]study.Answers{}
	for _, t := range s.TopicList {
		a := s.answers[sessionID][t.ID]
		sum := out[t.Subject]
		sum.Answered += a.Answered
		sum.Correct += a.Correct
		out[t.Subject] = sum
	}
	for subject, a := range s.loose[sessionID] {
		sum := out[subject]
		sum.Answered += a.Answered
		sum.Correct += a.Correct
		out[subject] = sum
	}
	for k, a := range out {
		if a.Answered == 0 {
			delete(out, k)
		}
	}
	return out, nil
}

func (s *Store) Sections(_ context.Context, sessionID, topicID string) ([]study.SectionRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("Sections"); err != nil {
		return nil, err
	}
	out := []study.SectionRef{}
	for _, sec := range s.topicSections(topicID) {
		out = append(out, study.SectionRef{ID: sec.ID, Title: sec.Title, Position: sec.Position,
			Studied: s.marks[sessionID][sec.ID]})
	}
	return out, nil
}

func (s *Store) Section(_ context.Context, sessionID, sectionID string) (study.SectionRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("Section"); err != nil {
		return study.SectionRow{}, err
	}
	sec, t, ok := s.section(sectionID)
	if !ok {
		return study.SectionRow{}, study.ErrNotFound
	}
	return study.SectionRow{ID: sec.ID, TopicID: t.ID, Subject: t.Subject, Title: sec.Title,
		Position: sec.Position, BodyMD: sec.BodyMD, Studied: s.marks[sessionID][sec.ID]}, nil
}

func (s *Store) MarkStudied(_ context.Context, sessionID, sectionID string, studied bool, _ time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastSession = sessionID
	if err := s.call("MarkStudied"); err != nil {
		return 0, err
	}
	if _, _, ok := s.section(sectionID); !ok {
		return 0, study.ErrNotFound
	}
	if s.marks == nil {
		s.marks = map[string]map[string]bool{}
	}
	if s.marks[sessionID] == nil {
		s.marks[sessionID] = map[string]bool{}
	}
	was, ever := s.marks[sessionID][sectionID]
	switch {
	case studied:
		s.marks[sessionID][sectionID] = true
		if !ever {
			return rewards.SectionXP, nil
		}
	case was:
		s.marks[sessionID][sectionID] = false
	}
	return 0, nil
}

func (s *Store) SearchDocs(context.Context) ([]study.Doc, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.call("SearchDocs"); err != nil {
		return nil, err
	}
	var out []study.Doc
	for _, t := range s.sortedTopics() {
		for _, sec := range s.topicSections(t.ID) {
			out = append(out, study.Doc{SectionID: sec.ID, Title: sec.Title, BodyMD: sec.BodyMD,
				TopicID: t.ID, TopicTitle: t.Title, Subject: t.Subject})
		}
	}
	return out, nil
}

func (s *Store) ContentVersion(context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.call("ContentVersion"); err != nil {
		return "", err
	}
	return s.Version, nil
}

// SetContent подменяет контент и версию — как повторная загрузка seed.
func (s *Store) SetContent(topics []Topic, sections []Section, version string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TopicList, s.SectionList, s.Version = topics, sections, version
}

func (s *Store) row(sessionID string, t Topic) study.TopicRow {
	r := study.TopicRow{ID: t.ID, Subject: t.Subject, Title: t.Title, Position: t.Position,
		Answers: s.answers[sessionID][t.ID]}
	for _, sec := range s.topicSections(t.ID) {
		r.SectionsTotal++
		if s.marks[sessionID][sec.ID] {
			r.SectionsDone++
		}
	}
	return r
}

func (s *Store) sortedTopics() []Topic {
	ts := slices.Clone(s.TopicList)
	slices.SortFunc(ts, func(a, b Topic) int {
		if c := strings.Compare(a.Subject, b.Subject); c != 0 {
			return c
		}
		return a.Position - b.Position
	})
	return ts
}

func (s *Store) topicSections(topicID string) []Section {
	var out []Section
	for _, sec := range s.SectionList {
		if sec.TopicID == topicID {
			out = append(out, sec)
		}
	}
	slices.SortFunc(out, func(a, b Section) int { return a.Position - b.Position })
	return out
}

func (s *Store) section(sectionID string) (Section, Topic, bool) {
	for _, sec := range s.SectionList {
		if sec.ID != sectionID {
			continue
		}
		for _, t := range s.TopicList {
			if t.ID == sec.TopicID {
				return sec, t, true
			}
		}
	}
	return Section{}, Topic{}, false
}

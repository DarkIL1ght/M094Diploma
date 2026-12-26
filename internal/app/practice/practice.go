// Package practice — раздел «Практика» (B-07): список ошибок, «карта дыр» и счётчики для хаба. Сами тесты —
// работа над ошибками и смешанный — в internal/app/quiz.
package practice

import (
	"cmp"
	"context"
	"slices"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// Mistake — действующий вопрос в «ошибках» (quiz.InMistakes). TopicID "" — вопрос без темы.
type Mistake struct {
	QuestionID, TextMD           string
	Subject, TopicID, TopicTitle string
	Mistakes                     int // сколько раз ответили неверно
	Streak                       int // верных ответов подряд
}

// Topics — темы с прогрессом: study.Store.
type Topics interface {
	// Topics — темы предмета по порядку; subject "" — темы всех предметов.
	Topics(ctx context.Context, sessionID, subject string) ([]study.TopicRow, error)
}

// Mistakes — список ошибок пользователя.
type Mistakes interface {
	// Mistakes — ошибки по порядку тем (вопросы без темы последними), в теме первыми недавние.
	Mistakes(ctx context.Context, sessionID string) ([]Mistake, error)
}

// Service — сценарии «Практики».
type Service struct {
	topics   Topics
	mistakes Mistakes
}

// New создаёт сервис.
func New(topics Topics, mistakes Mistakes) *Service {
	return &Service{topics: topics, mistakes: mistakes}
}

// WeakTopic — слабая тема на хабе практики.
type WeakTopic struct {
	ID, Title, Subject string
	Accuracy           float64
}

// Summary — счётчики хаба. WeakTopics — от самой слабой.
type Summary struct {
	MistakesCount int
	WeakTopics    []WeakTopic
}

// MistakeTopic — ошибки одной темы. ID "" — вопросы без темы.
type MistakeTopic struct {
	ID, Title string
	Questions []Mistake
}

// MistakeGroup — ошибки предмета по темам.
type MistakeGroup struct {
	Subject string
	Topics  []MistakeTopic
}

// MistakeList — все ошибки по предметам и темам.
type MistakeList struct {
	Total  int
	Groups []MistakeGroup
}

// GapTopic — клетка «карты дыр»; Accuracy nil — ответов меньше study.MinAnswers.
type GapTopic struct {
	ID, Title string
	Accuracy  *float64
	Answered  int
}

// GapSubject — строка «карты дыр».
type GapSubject struct {
	ID, Title string
	Topics    []GapTopic
}

// Summary — счётчики для хаба практики.
func (s *Service) Summary(ctx context.Context, sessionID string) (Summary, error) {
	mistakes, err := s.mistakes.Mistakes(ctx, sessionID)
	if err != nil {
		return Summary{}, err
	}
	rows, err := s.topics.Topics(ctx, sessionID, "")
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{MistakesCount: len(mistakes)}
	for _, r := range rows {
		if r.Answers.Weak() {
			sum.WeakTopics = append(sum.WeakTopics, WeakTopic{ID: r.ID, Title: r.Title, Subject: r.Subject, Accuracy: *r.Answers.Accuracy()})
		}
	}
	slices.SortStableFunc(sum.WeakTopics, func(a, b WeakTopic) int { return cmp.Compare(a.Accuracy, b.Accuracy) })
	return sum, nil
}

// Mistakes — ошибки по предметам (в порядке КТ) и темам.
func (s *Service) Mistakes(ctx context.Context, sessionID string) (MistakeList, error) {
	rows, err := s.mistakes.Mistakes(ctx, sessionID)
	if err != nil {
		return MistakeList{}, err
	}
	type key struct{ subject, topicID string } // вопросы без темы бывают в разных предметах
	at := map[key]int{}                        // тема → её место в topics предмета
	topics := map[string][]MistakeTopic{}      // предмет → темы
	for _, m := range rows {
		k := key{m.Subject, m.TopicID}
		i, ok := at[k]
		if !ok {
			title := m.TopicTitle
			if m.TopicID == "" {
				title = "Без темы"
			}
			i = len(topics[m.Subject])
			at[k] = i
			topics[m.Subject] = append(topics[m.Subject], MistakeTopic{ID: m.TopicID, Title: title})
		}
		topics[m.Subject][i].Questions = append(topics[m.Subject][i].Questions, m)
	}
	list := MistakeList{Total: len(rows)}
	for _, subject := range content.Subjects {
		if len(topics[subject]) > 0 {
			list.Groups = append(list.Groups, MistakeGroup{Subject: subject, Topics: topics[subject]})
		}
	}
	return list, nil
}

// Gaps — точность по темам для «карты дыр»: все четыре предмета, даже если тем в них ещё нет.
func (s *Service) Gaps(ctx context.Context, sessionID string) ([]GapSubject, error) {
	rows, err := s.topics.Topics(ctx, sessionID, "")
	if err != nil {
		return nil, err
	}
	out := make([]GapSubject, len(content.Subjects))
	for i, id := range content.Subjects {
		out[i] = GapSubject{ID: id, Title: study.SubjectTitle(id)}
		for _, r := range rows {
			if r.Subject == id {
				out[i].Topics = append(out[i].Topics, GapTopic{ID: r.ID, Title: r.Title, Accuracy: r.Answers.Accuracy(), Answered: r.Answers.Answered})
			}
		}
	}
	return out, nil
}

package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// Practice — HTTP-слой «Практики» (B-07): счётчики, ошибки, «карта дыр». Все маршруты — для сессии.
type Practice struct {
	svc *practice.Service
	log *slog.Logger
}

// NewPractice создаёт HTTP-слой «Практики».
func NewPractice(svc *practice.Service, log *slog.Logger) *Practice {
	return &Practice{svc: svc, log: log}
}

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Practice) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	get := func(f http.HandlerFunc) Methods { return Methods{http.MethodGet: require(f)} }
	mux.Handle("/api/practice/summary", get(h.summary))
	mux.Handle("/api/practice/mistakes", get(h.mistakes))
	mux.Handle("/api/practice/gaps", get(h.gaps))
}

// summary: GET /api/practice/summary.
func (h *Practice) summary(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	sum, err := h.svc.Summary(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := practiceSummaryJSON{MistakesCount: sum.MistakesCount, WeakTopicsCount: len(sum.WeakTopics),
		WeakTopics: make([]weakTopicJSON, len(sum.WeakTopics))}
	for i, t := range sum.WeakTopics {
		out.WeakTopics[i] = weakTopicJSON{TopicID: t.ID, Title: t.Title, Subject: t.Subject, Accuracy: t.Accuracy}
	}
	respond.JSON(w, http.StatusOK, out)
}

// mistakes: GET /api/practice/mistakes.
func (h *Practice) mistakes(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	list, err := h.svc.Mistakes(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := mistakesJSON{Total: list.Total, RequiredStreak: quiz.RequiredStreak, Groups: make([]mistakeGroupJSON, len(list.Groups))}
	for i, g := range list.Groups {
		group := mistakeGroupJSON{Subject: g.Subject, Topics: make([]mistakeTopicJSON, len(g.Topics))}
		for j, t := range g.Topics {
			topic := mistakeTopicJSON{TopicID: optional(t.ID), Title: t.Title, Questions: make([]mistakeJSON, len(t.Questions))}
			for k, q := range t.Questions {
				topic.Questions[k] = mistakeJSON{QuestionID: q.QuestionID, TextMD: q.TextMD, MistakesCount: q.Mistakes, CorrectStreak: q.Streak}
			}
			group.Topics[j] = topic
		}
		out.Groups[i] = group
	}
	respond.JSON(w, http.StatusOK, out)
}

// gaps: GET /api/practice/gaps.
func (h *Practice) gaps(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	subjects, err := h.svc.Gaps(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := gapsJSON{WeakThreshold: study.WeakThreshold, MinAnswers: study.MinAnswers, Subjects: make([]gapSubjectJSON, len(subjects))}
	for i, s := range subjects {
		subject := gapSubjectJSON{Subject: s.ID, Title: s.Title, Topics: make([]gapTopicJSON, len(s.Topics))}
		for j, t := range s.Topics {
			subject.Topics[j] = gapTopicJSON{ID: t.ID, Title: t.Title, Accuracy: t.Accuracy, Answered: t.Answered}
		}
		out.Subjects[i] = subject
	}
	respond.JSON(w, http.StatusOK, out)
}

func (h *Practice) fail(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "ошибка практики", "error", err)
	respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
}

// Ответы по контракту (api/openapi.yaml): PracticeSummary, Mistakes, Gaps.

type practiceSummaryJSON struct {
	MistakesCount   int             `json:"mistakes_count"`
	WeakTopicsCount int             `json:"weak_topics_count"`
	WeakTopics      []weakTopicJSON `json:"weak_topics"`
}

type weakTopicJSON struct {
	TopicID  string  `json:"topic_id"`
	Title    string  `json:"title"`
	Subject  string  `json:"subject"`
	Accuracy float64 `json:"accuracy"`
}

type mistakesJSON struct {
	Total          int                `json:"total"`
	RequiredStreak int                `json:"required_streak"`
	Groups         []mistakeGroupJSON `json:"groups"`
}

type mistakeGroupJSON struct {
	Subject string             `json:"subject"`
	Topics  []mistakeTopicJSON `json:"topics"`
}

type mistakeTopicJSON struct {
	TopicID   *string       `json:"topic_id"`
	Title     string        `json:"title"`
	Questions []mistakeJSON `json:"questions"`
}

type mistakeJSON struct {
	QuestionID    string `json:"question_id"`
	TextMD        string `json:"text_md"`
	MistakesCount int    `json:"mistakes_count"`
	CorrectStreak int    `json:"correct_streak"`
}

type gapsJSON struct {
	WeakThreshold float64          `json:"weak_threshold"`
	MinAnswers    int              `json:"min_answers"`
	Subjects      []gapSubjectJSON `json:"subjects"`
}

type gapSubjectJSON struct {
	Subject string         `json:"subject"`
	Title   string         `json:"title"`
	Topics  []gapTopicJSON `json:"topics"`
}

type gapTopicJSON struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Accuracy *float64 `json:"accuracy"`
	Answered int      `json:"answered"`
}

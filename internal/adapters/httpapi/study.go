package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// Ограничения поиска — из контракта (GET /api/search).
const (
	searchMinQuery     = 2
	searchMaxQuery     = 100
	searchDefaultLimit = 8
	searchMaxLimit     = 20

	maxStudiedBody = 1 << 10 // {"studied": true}
)

// Study — HTTP-слой «Учёбы» (B-05): предметы, темы, уроки, «Изучено», поиск. Все маршруты — для сессии.
type Study struct {
	svc *study.Service
	log *slog.Logger
}

// NewStudy создаёт HTTP-слой «Учёбы».
func NewStudy(svc *study.Service, log *slog.Logger) *Study { return &Study{svc: svc, log: log} }

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Study) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	get := func(f http.HandlerFunc) Methods { return Methods{http.MethodGet: require(f)} }
	mux.Handle("/api/subjects", get(h.subjects))
	mux.Handle("/api/subjects/{subject}/topics", get(h.topics))
	mux.Handle("/api/topics/{topicId}", get(h.topic))
	mux.Handle("/api/sections/{sectionId}", get(h.section))
	mux.Handle("/api/sections/{sectionId}/studied", Methods{http.MethodPut: require(middleware.RequireJSON(http.HandlerFunc(h.studied)))})
	mux.Handle("/api/search", get(h.search))
}

// subjects: GET /api/subjects.
func (h *Study) subjects(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	subjects, err := h.svc.Subjects(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items := make([]subjectJSON, len(subjects))
	for i, s := range subjects {
		items[i] = subjectJSON{ID: s.ID, Title: s.Title, TopicsTotal: s.TopicsTotal, TopicsDone: s.TopicsDone, Accuracy: s.Accuracy}
	}
	respond.JSON(w, http.StatusOK, itemsJSON[subjectJSON]{Items: items})
}

// topics: GET /api/subjects/{subject}/topics.
func (h *Study) topics(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	topics, err := h.svc.Topics(r.Context(), sess.ID, r.PathValue("subject"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items := make([]topicJSON, len(topics))
	for i, t := range topics {
		items[i] = newTopicJSON(t)
	}
	respond.JSON(w, http.StatusOK, itemsJSON[topicJSON]{Items: items})
}

// topic: GET /api/topics/{topicId}.
func (h *Study) topic(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	d, err := h.svc.Topic(r.Context(), sess.ID, r.PathValue("topicId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := topicDetailJSON{topicJSON: newTopicJSON(d.Topic), Sections: make([]sectionRefJSON, len(d.Sections)),
		ContinueSectionID: optional(d.ContinueSectionID)}
	for i, s := range d.Sections {
		out.Sections[i] = sectionRefJSON{ID: s.ID, Title: s.Title, Position: s.Position, Studied: s.Studied}
	}
	respond.JSON(w, http.StatusOK, out)
}

// section: GET /api/sections/{sectionId}.
func (h *Study) section(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	s, err := h.svc.Section(r.Context(), sess.ID, r.PathValue("sectionId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := sectionJSON{ID: s.ID, TopicID: s.TopicID, Subject: s.Subject, Title: s.Title, Position: s.Position,
		BodyMD: s.BodyMD, Studied: s.Studied, PrevSectionID: optional(s.PrevID), NextSectionID: optional(s.NextID),
		TOC: make([]tocJSON, len(s.TOC))}
	for i, t := range s.TOC {
		out.TOC[i] = tocJSON{ID: t.ID, Title: t.Title, Studied: t.Studied}
	}
	respond.JSON(w, http.StatusOK, out)
}

// studied: PUT /api/sections/{sectionId}/studied.
func (h *Study) studied(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxStudiedBody)
	var body struct {
		Studied *bool `json:"studied"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Studied == nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			respond.Err(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Тело запроса слишком большое")
			return
		}
		respond.Err(w, http.StatusBadRequest, "bad_request", "Ожидается JSON с полем studied")
		return
	}
	sess, _ := SessionFrom(r.Context())
	xp, err := h.svc.MarkStudied(r.Context(), sess.ID, r.PathValue("sectionId"), *body.Studied)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, studiedJSON{Studied: *body.Studied, XPAwarded: xp})
}

// search: GET /api/search?q=…&limit=….
func (h *Study) search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if n := utf8.RuneCountInString(q); n < searchMinQuery || n > searchMaxQuery {
		respond.Err(w, http.StatusBadRequest, "bad_request", "Запрос — от 2 до 100 знаков")
		return
	}
	limit := searchDefaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > searchMaxLimit {
			respond.Err(w, http.StatusBadRequest, "bad_request", "limit — число от 1 до 20")
			return
		}
		limit = n
	}
	results, err := h.svc.Search(r.Context(), q, limit)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := searchJSON{Query: q, Results: make([]searchResultJSON, len(results))}
	for i, s := range results {
		out.Results[i] = searchResultJSON{SectionID: s.SectionID, Title: s.Title, TopicID: s.TopicID,
			TopicTitle: s.TopicTitle, Subject: s.Subject, Snippet: s.Snippet}
	}
	respond.JSON(w, http.StatusOK, out)
}

func (h *Study) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, study.ErrNotFound) {
		respond.Err(w, http.StatusNotFound, "not_found", "Не найдено")
		return
	}
	h.log.ErrorContext(r.Context(), "ошибка учёбы", "error", err)
	respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
}

// optional: пустая строка — null.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Ответы по контракту (api/openapi.yaml): Subject, Topic, TopicDetail, Section, SearchResult.

type itemsJSON[T any] struct {
	Items []T `json:"items"`
}

type subjectJSON struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	TopicsTotal int      `json:"topics_total"`
	TopicsDone  int      `json:"topics_done"`
	Accuracy    *float64 `json:"accuracy"`
}

type topicJSON struct {
	ID            string   `json:"id"`
	Subject       string   `json:"subject"`
	Title         string   `json:"title"`
	Position      int      `json:"position"`
	Status        string   `json:"status"`
	SectionsTotal int      `json:"sections_total"`
	SectionsDone  int      `json:"sections_done"`
	Accuracy      *float64 `json:"accuracy"`
}

func newTopicJSON(t study.Topic) topicJSON {
	return topicJSON{ID: t.ID, Subject: t.Subject, Title: t.Title, Position: t.Position, Status: string(t.Status),
		SectionsTotal: t.SectionsTotal, SectionsDone: t.SectionsDone, Accuracy: t.Accuracy}
}

type topicDetailJSON struct {
	topicJSON
	Sections          []sectionRefJSON `json:"sections"`
	ContinueSectionID *string          `json:"continue_section_id"`
}

type sectionRefJSON struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Position int    `json:"position"`
	Studied  bool   `json:"studied"`
}

type sectionJSON struct {
	ID            string    `json:"id"`
	TopicID       string    `json:"topic_id"`
	Subject       string    `json:"subject"`
	Title         string    `json:"title"`
	Position      int       `json:"position"`
	BodyMD        string    `json:"body_md"`
	Studied       bool      `json:"studied"`
	PrevSectionID *string   `json:"prev_section_id"`
	NextSectionID *string   `json:"next_section_id"`
	TOC           []tocJSON `json:"toc"`
}

type tocJSON struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Studied bool   `json:"studied"`
}

type studiedJSON struct {
	Studied   bool `json:"studied"`
	XPAwarded int  `json:"xp_awarded"`
}

type searchJSON struct {
	Query   string             `json:"query"`
	Results []searchResultJSON `json:"results"`
}

type searchResultJSON struct {
	SectionID  string `json:"section_id"`
	Title      string `json:"title"`
	TopicID    string `json:"topic_id"`
	TopicTitle string `json:"topic_title"`
	Subject    string `json:"subject"`
	Snippet    string `json:"snippet"`
}

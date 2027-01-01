package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

const (
	maxTestCreateBody = 4 << 10 // TestCreate: режим, тема, до четырёх предметов
	maxAnswerBody     = 4 << 10 // AnswerBody: до восьми идентификаторов вариантов
)

// noQuestions — сообщение 409 no_questions по режиму теста.
var noQuestions = map[string]string{
	quiz.ModeTopic:    "В теме пока нет вопросов",
	quiz.ModeMistakes: "Ошибок нет",
	quiz.ModeMixed:    "В выбранных предметах пока нет вопросов",
}

// noQuestionsMessage — сообщение 409 no_questions; у незнакомого режима — общее.
func noQuestionsMessage(mode string) string {
	if msg, ok := noQuestions[mode]; ok {
		return msg
	}
	return "Нет подходящих вопросов"
}

// Tests — HTTP-слой тестов (B-06, режимы практики — B-07). Все маршруты — для сессии.
type Tests struct {
	svc *quiz.Service
	log *slog.Logger
}

// NewTests создаёт HTTP-слой тестов.
func NewTests(svc *quiz.Service, log *slog.Logger) *Tests { return &Tests{svc: svc, log: log} }

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Tests) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	jsonBody := func(f http.HandlerFunc) http.Handler { return require(middleware.RequireJSON(f)) }
	mux.Handle("/api/tests", Methods{http.MethodPost: jsonBody(h.create)})
	mux.Handle("/api/tests/{attemptId}", Methods{http.MethodGet: require(http.HandlerFunc(h.get))})
	mux.Handle("/api/tests/{attemptId}/answers/{questionId}", Methods{http.MethodPut: jsonBody(h.answer)})
	// без тела, как POST /api/session/recovery-key; от чужих сайтов защищает SameSite у cookie сессии
	mux.Handle("/api/tests/{attemptId}/finish", Methods{http.MethodPost: require(http.HandlerFunc(h.finish))})
	mux.Handle("/api/tests/{attemptId}/review", Methods{http.MethodGet: require(http.HandlerFunc(h.review))})
}

// create: POST /api/tests.
func (h *Tests) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode     string   `json:"mode"`
		TopicID  string   `json:"topic_id"`
		Subjects []string `json:"subjects"`
		Count    *int     `json:"count"`
		WeakBias bool     `json:"weak_bias"`
	}
	if !decodeBody(w, r, maxTestCreateBody, &body, "Ожидается JSON с полем mode") {
		return
	}
	sess, _ := SessionFrom(r.Context())
	a, created, err := h.svc.Create(r.Context(), sess.ID, quiz.CreateRequest{Mode: body.Mode, TopicID: body.TopicID,
		Subjects: body.Subjects, Count: body.Count, WeakBias: body.WeakBias})
	if errors.Is(err, quiz.ErrNoQuestions) {
		respond.Err(w, http.StatusConflict, "no_questions", noQuestionsMessage(body.Mode))
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	respond.JSON(w, status, createdAttemptJSON{attemptJSON: newAttemptJSON(a), Resumed: !created})
}

// get: GET /api/tests/{attemptId}.
func (h *Tests) get(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	a, err := h.svc.Get(r.Context(), sess.ID, r.PathValue("attemptId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, newAttemptJSON(a))
}

// answer: PUT /api/tests/{attemptId}/answers/{questionId}.
func (h *Tests) answer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Selected *[]string `json:"selected"`
	}
	if !decodeBody(w, r, maxAnswerBody, &body, "Ожидается JSON с полем selected") {
		return
	}
	if body.Selected == nil {
		respond.Err(w, http.StatusBadRequest, "bad_request", "Ожидается JSON с полем selected")
		return
	}
	sess, _ := SessionFrom(r.Context())
	if err := h.svc.Answer(r.Context(), sess.ID, r.PathValue("attemptId"), r.PathValue("questionId"), *body.Selected); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// finish: POST /api/tests/{attemptId}/finish.
func (h *Tests) finish(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	res, err := h.svc.Finish(r.Context(), sess.ID, r.PathValue("attemptId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	level := rewards.Level(res.XPAfter)
	respond.JSON(w, http.StatusOK, testResultJSON{
		AttemptID: res.AttemptID, Correct: res.Correct, Total: res.Total, Accuracy: res.Accuracy(),
		TimeSeconds: res.Seconds(), XPAwarded: res.XPAwarded,
		LeveledUp: level > rewards.Level(res.XPBefore), Level: level, XPToNext: rewards.XPToNext(res.XPAfter),
		Achievements: unlocksJSON(res.Achievements), MistakesAdded: res.MistakesAdded,
	})
}

// review: GET /api/tests/{attemptId}/review?only_mistakes=….
func (h *Tests) review(w http.ResponseWriter, r *http.Request) {
	only, ok := onlyMistakes(w, r)
	if !ok {
		return
	}
	sess, _ := SessionFrom(r.Context())
	attemptID := r.PathValue("attemptId")
	items, err := h.svc.Review(r.Context(), sess.ID, attemptID, only)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := reviewJSON{AttemptID: attemptID, Items: make([]reviewItemJSON, len(items))}
	for i, it := range items {
		var listen *string
		if it.Question.ListenText != "" {
			listen = &it.Question.ListenText
		}
		out.Items[i] = reviewItemJSON{Number: it.Number, Question: newQuestionJSON(it.Question), Selected: nonNil(it.Selected),
			Correct: nonNil(it.Correct), IsCorrect: it.IsCorrect, ExplanationMD: it.ExplanationMD,
			SectionID: optional(it.SectionID), ListenText: listen}
	}
	respond.JSON(w, http.StatusOK, out)
}

// onlyMistakes читает параметр only_mistakes; если он неверный, отвечает 400 и возвращает ok = false.
func onlyMistakes(w http.ResponseWriter, r *http.Request) (only, ok bool) {
	switch r.URL.Query().Get("only_mistakes") {
	case "", "false":
		return false, true
	case "true":
		return true, true
	}
	respond.Err(w, http.StatusBadRequest, "bad_request", "only_mistakes — true или false")
	return false, false
}

func (h *Tests) fail(w http.ResponseWriter, r *http.Request, err error) {
	var bad *quiz.InvalidError
	switch {
	case errors.As(err, &bad):
		respond.Err(w, http.StatusBadRequest, "bad_request", bad.Message)
	case errors.Is(err, quiz.ErrNotFound):
		respond.Err(w, http.StatusNotFound, "not_found", "Не найдено")
	case errors.Is(err, quiz.ErrFinished):
		respond.Err(w, http.StatusConflict, "attempt_finished", "Тест уже завершён")
	case errors.Is(err, quiz.ErrNotFinished):
		respond.Err(w, http.StatusConflict, "attempt_not_finished", "Сначала завершите тест")
	default:
		h.log.ErrorContext(r.Context(), "ошибка теста", "error", err)
		respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
	}
}

// decodeBody читает JSON-тело не больше limit байт; при ошибке отвечает 413 или 400 и возвращает false.
func decodeBody(w http.ResponseWriter, r *http.Request, limit int64, v any, msg string) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			respond.Err(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Тело запроса слишком большое")
			return false
		}
		respond.Err(w, http.StatusBadRequest, "bad_request", msg)
		return false
	}
	return true
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Ответы по контракту (api/openapi.yaml): TestAttempt, Question, TestResult, ReviewItem.

type attemptJSON struct {
	ID        string              `json:"id"`
	Mode      string              `json:"mode"`
	Title     string              `json:"title"`
	Status    string              `json:"status"`
	StartedAt time.Time           `json:"started_at"`
	Questions []questionJSON      `json:"questions"`
	Answers   map[string][]string `json:"answers"`
}

// createdAttemptJSON — ответ POST /api/tests. Resumed — отдан незавершённый тест, настройки запроса не применены:
// по коду 200/201 это тоже видно, но клиент (web/api.js) получает только тело.
type createdAttemptJSON struct {
	attemptJSON
	Resumed bool `json:"resumed"`
}

func newAttemptJSON(a quiz.Attempt) attemptJSON {
	out := attemptJSON{ID: a.ID, Mode: a.Mode, Title: a.Title, Status: a.Status, StartedAt: a.StartedAt.UTC(),
		Questions: make([]questionJSON, len(a.Questions)), Answers: a.Answers}
	if out.Answers == nil {
		out.Answers = map[string][]string{}
	}
	for i, q := range a.Questions {
		out.Questions[i] = newQuestionJSON(q)
	}
	return out
}

type questionJSON struct {
	ID             string              `json:"id"`
	Subject        string              `json:"subject"`
	TopicID        *string             `json:"topic_id"`
	Kind           string              `json:"kind"`
	TextMD         string              `json:"text_md"`
	Code           *codeJSON           `json:"code"`
	SharedMaterial *sharedMaterialJSON `json:"shared_material"`
	Listen         *listenJSON         `json:"listen"`
	Options        []optionJSON        `json:"options"`
}

type codeJSON struct {
	Lang   string `json:"lang"`
	Source string `json:"source"`
}

type sharedMaterialJSON struct {
	ID     string `json:"id"`
	BodyMD string `json:"body_md"`
}

type listenJSON struct {
	Text string `json:"text"`
	Lang string `json:"lang"`
}

type optionJSON struct {
	ID     string `json:"id"`
	TextMD string `json:"text_md"`
}

func newQuestionJSON(q quiz.Question) questionJSON {
	out := questionJSON{ID: q.ID, Subject: q.Subject, TopicID: optional(q.TopicID), Kind: q.Kind, TextMD: q.TextMD,
		Options: make([]optionJSON, len(q.Options))}
	if q.CodeLang != "" {
		out.Code = &codeJSON{Lang: q.CodeLang, Source: q.CodeSource}
	}
	if q.SharedID != "" {
		out.SharedMaterial = &sharedMaterialJSON{ID: q.SharedID, BodyMD: q.SharedBodyMD}
	}
	if q.ListenText != "" {
		out.Listen = &listenJSON{Text: q.ListenText, Lang: q.ListenLang}
	}
	for i, o := range q.Options {
		out.Options[i] = optionJSON{ID: o.ID, TextMD: o.TextMD}
	}
	return out
}

type testResultJSON struct {
	AttemptID     string                  `json:"attempt_id"`
	Correct       int                     `json:"correct"`
	Total         int                     `json:"total"`
	Accuracy      float64                 `json:"accuracy"`
	TimeSeconds   int                     `json:"time_seconds"`
	XPAwarded     int                     `json:"xp_awarded"`
	LeveledUp     bool                    `json:"leveled_up"`
	Level         int                     `json:"level"`
	XPToNext      int                     `json:"xp_to_next"`
	Achievements  []achievementUnlockJSON `json:"achievements"`
	MistakesAdded int                     `json:"mistakes_added"`
}

type reviewJSON struct {
	AttemptID string           `json:"attempt_id"`
	Items     []reviewItemJSON `json:"items"`
}

type reviewItemJSON struct {
	Number        int          `json:"number"`
	Question      questionJSON `json:"question"`
	Selected      []string     `json:"selected"`
	Correct       []string     `json:"correct"`
	IsCorrect     bool         `json:"is_correct"`
	ExplanationMD string       `json:"explanation_md"`
	SectionID     *string      `json:"section_id"`
	ListenText    *string      `json:"listen_text"`
}

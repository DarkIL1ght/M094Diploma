package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
)

const maxKTCreateBody = 1 << 10 // {"track": "research"}

// KT — HTTP-слой пробного КТ (B-08). Все маршруты — для сессии.
type KT struct {
	svc *kt.Service
	log *slog.Logger
}

// NewKT создаёт HTTP-слой пробного КТ.
func NewKT(svc *kt.Service, log *slog.Logger) *KT { return &KT{svc: svc, log: log} }

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *KT) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	get := func(f http.HandlerFunc) Methods { return Methods{http.MethodGet: require(f)} }
	// без тела; от чужих сайтов защищает SameSite у cookie сессии
	post := func(f http.HandlerFunc) Methods { return Methods{http.MethodPost: require(f)} }
	jsonBody := func(f http.HandlerFunc) http.Handler { return require(middleware.RequireJSON(f)) }
	mux.Handle("/api/kt/config", get(h.config))
	mux.Handle("/api/kt/attempts", Methods{http.MethodGet: require(http.HandlerFunc(h.list)), http.MethodPost: jsonBody(h.create)})
	mux.Handle("/api/kt/attempts/{attemptId}", get(h.get))
	mux.Handle("/api/kt/attempts/{attemptId}/tasks/{taskId}", get(h.task))
	mux.Handle("/api/kt/attempts/{attemptId}/tasks/{taskId}/answer", Methods{http.MethodPut: jsonBody(h.answer)})
	mux.Handle("/api/kt/attempts/{attemptId}/tasks/{taskId}/listen", post(h.listen))
	mux.Handle("/api/kt/attempts/{attemptId}/finish", post(h.finish))
	mux.Handle("/api/kt/attempts/{attemptId}/result", get(h.result))
	mux.Handle("/api/kt/attempts/{attemptId}/review", get(h.review))
}

// config: GET /api/kt/config.
func (h *KT) config(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, h.svc.Config())
}

// list: GET /api/kt/attempts.
func (h *KT) list(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	attempts, now, err := h.svc.List(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items := make([]ktListItemJSON, len(attempts))
	for i, a := range attempts {
		it := ktListItemJSON{ID: a.ID, Track: a.Track, Status: a.Status, Active: a.Status == kt.Active, StartedAt: a.StartedAt.UTC(),
			MaxPoints: a.MaxPoints, AnsweredCount: a.Answered, TasksCount: a.Tasks, Partial: a.Partial}
		if it.Active {
			left := a.Remaining(now)
			it.RemainingSeconds = &left
		} else {
			it.Total, it.Passed = &a.Total, &a.Passed
		}
		items[i] = it
	}
	respond.JSON(w, http.StatusOK, itemsJSON[ktListItemJSON]{Items: items})
}

// create: POST /api/kt/attempts.
func (h *KT) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Track string `json:"track"`
	}
	if !decodeBody(w, r, maxKTCreateBody, &body, "Ожидается JSON с полем track") {
		return
	}
	sess, _ := SessionFrom(r.Context())
	a, err := h.svc.Start(r.Context(), sess.ID, body.Track)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusCreated, newKTAttemptJSON(a))
}

// get: GET /api/kt/attempts/{attemptId}.
func (h *KT) get(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	a, err := h.svc.Get(r.Context(), sess.ID, r.PathValue("attemptId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, newKTAttemptJSON(a))
}

// task: GET /api/kt/attempts/{attemptId}/tasks/{taskId}.
func (h *KT) task(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	t, err := h.svc.Task(r.Context(), sess.ID, r.PathValue("attemptId"), r.PathValue("taskId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := ktTaskJSON{questionJSON: newQuestionJSON(t.Question), Block: t.Block, Position: t.Position,
		Selected: nonNil(t.Selected), Flagged: t.Flagged, CalculatorAllowed: t.CalculatorAllowed}
	if t.Question.ListenText != "" {
		out.Listen = &ktListenJSON{Text: t.Question.ListenText, Lang: t.Question.ListenLang, PlaysLeft: t.PlaysLeft, MaxPlays: t.MaxPlays}
	}
	respond.JSON(w, http.StatusOK, out)
}

// answer: PUT /api/kt/attempts/{attemptId}/tasks/{taskId}/answer.
func (h *KT) answer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Selected *[]string `json:"selected"`
		Flagged  *bool     `json:"flagged"`
	}
	if !decodeBody(w, r, maxAnswerBody, &body, "Ожидается JSON с полем selected или flagged") {
		return
	}
	sess, _ := SessionFrom(r.Context())
	t, left, err := h.svc.Answer(r.Context(), sess.ID, r.PathValue("attemptId"), r.PathValue("taskId"),
		kt.Answer{Selected: body.Selected, Flagged: body.Flagged})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, ktAnswerJSON{Task: newKTTaskSummaryJSON(t), RemainingSeconds: left})
}

// listen: POST /api/kt/attempts/{attemptId}/tasks/{taskId}/listen.
func (h *KT) listen(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	left, err := h.svc.Listen(r.Context(), sess.ID, r.PathValue("attemptId"), r.PathValue("taskId"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	respond.JSON(w, http.StatusOK, map[string]int{"plays_left": left})
}

// finish: POST /api/kt/attempts/{attemptId}/finish.
func (h *KT) finish(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	res, err := h.svc.Finish(r.Context(), sess.ID, r.PathValue("attemptId"))
	h.writeResult(w, r, res, err)
}

// result: GET /api/kt/attempts/{attemptId}/result.
func (h *KT) result(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	res, err := h.svc.Result(r.Context(), sess.ID, r.PathValue("attemptId"))
	h.writeResult(w, r, res, err)
}

func (h *KT) writeResult(w http.ResponseWriter, r *http.Request, res kt.Result, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := ktResultJSON{AttemptID: res.ID, Track: res.Track, Total: res.Total, MaxPoints: res.MaxPoints, PassPoints: res.PassPoints,
		Passed: res.Passed, Blocks: make([]ktBlockResultJSON, len(res.Blocks)), PreviousTotal: res.Previous,
		TimeSpentSeconds: res.Seconds(), Partial: res.Partial, XPAwarded: res.XPAwarded, Achievements: unlocksJSON(res.Achievements)}
	for i, b := range res.Blocks {
		out.Blocks[i] = ktBlockResultJSON{Block: b.ID, Title: b.Title, Score: b.Score, Max: b.Max, Threshold: b.Threshold, Passed: b.Passed, Partial: b.Partial}
	}
	respond.JSON(w, http.StatusOK, out)
}

// review: GET /api/kt/attempts/{attemptId}/review?block=…&only_mistakes=….
func (h *KT) review(w http.ResponseWriter, r *http.Request) {
	only, ok := onlyMistakes(w, r)
	if !ok {
		return
	}
	sess, _ := SessionFrom(r.Context())
	attemptID := r.PathValue("attemptId")
	items, err := h.svc.Review(r.Context(), sess.ID, attemptID, r.URL.Query().Get("block"), only)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := ktReviewJSON{AttemptID: attemptID, Items: make([]ktReviewItemJSON, len(items))}
	for i, it := range items {
		out.Items[i] = ktReviewItemJSON{Block: it.Block, Points: it.Points, reviewItemJSON: reviewItemJSON{Number: it.Number,
			Question: newQuestionJSON(it.Question), Selected: nonNil(it.Selected), Correct: nonNil(it.Correct), IsCorrect: it.IsCorrect,
			ExplanationMD: it.ExplanationMD, SectionID: optional(it.SectionID), ListenText: optional(it.Question.ListenText)}}
	}
	respond.JSON(w, http.StatusOK, out)
}

func (h *KT) fail(w http.ResponseWriter, r *http.Request, err error) {
	var bad *quiz.InvalidError
	var active *kt.ActiveError
	switch {
	case errors.As(err, &bad):
		respond.Err(w, http.StatusBadRequest, "bad_request", bad.Message)
	case errors.As(err, &active):
		respond.ErrDetails(w, http.StatusConflict, "attempt_active", "Есть незавершённая попытка", map[string]string{"attempt_id": active.AttemptID})
	case errors.Is(err, kt.ErrNotFound):
		respond.Err(w, http.StatusNotFound, "not_found", "Не найдено")
	case errors.Is(err, kt.ErrNoQuestions):
		respond.Err(w, http.StatusConflict, "no_questions", "Вопросов для пробного КТ пока нет")
	case errors.Is(err, kt.ErrFinished):
		respond.Err(w, http.StatusConflict, "attempt_finished", "Попытка уже завершена")
	case errors.Is(err, kt.ErrExpired):
		respond.Err(w, http.StatusConflict, "attempt_expired", "Время вышло")
	case errors.Is(err, kt.ErrNotFinished):
		respond.Err(w, http.StatusConflict, "attempt_not_finished", "Экзамен ещё идёт")
	case errors.Is(err, kt.ErrListenLimit):
		respond.Err(w, http.StatusConflict, "listen_limit", "Прослушиваний больше нет")
	default:
		h.log.ErrorContext(r.Context(), "ошибка пробного КТ", "error", err)
		respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
	}
}

// Ответы по контракту (api/openapi.yaml): KtAttemptListItem, KtAttempt, KtTask, KtResult, ReviewItem.

type ktListItemJSON struct {
	ID               string    `json:"id"`
	Track            string    `json:"track"`
	Status           string    `json:"status"`
	Active           bool      `json:"active"`
	StartedAt        time.Time `json:"started_at"`
	Total            *int      `json:"total"`
	MaxPoints        int       `json:"max_points"`
	Passed           *bool     `json:"passed"`
	RemainingSeconds *int      `json:"remaining_seconds"`
	AnsweredCount    int       `json:"answered_count"`
	TasksCount       int       `json:"tasks_count"`
	Partial          bool      `json:"partial"`
}

type ktTaskSummaryJSON struct {
	ID       string `json:"id"`
	Block    string `json:"block"`
	Position int    `json:"position"`
	Answered bool   `json:"answered"`
	Flagged  bool   `json:"flagged"`
}

func newKTTaskSummaryJSON(t kt.TaskState) ktTaskSummaryJSON {
	return ktTaskSummaryJSON{ID: t.ID, Block: t.Block, Position: t.Position, Answered: t.Answered, Flagged: t.Flagged}
}

type ktAttemptJSON struct {
	ID               string              `json:"id"`
	Track            string              `json:"track"`
	Status           string              `json:"status"`
	StartedAt        time.Time           `json:"started_at"`
	DeadlineAt       time.Time           `json:"deadline_at"`
	ServerTime       time.Time           `json:"server_time"`
	RemainingSeconds int                 `json:"remaining_seconds"`
	Partial          bool                `json:"partial"`
	Tasks            []ktTaskSummaryJSON `json:"tasks"`
}

func newKTAttemptJSON(a kt.State) ktAttemptJSON {
	out := ktAttemptJSON{ID: a.ID, Track: a.Track, Status: a.Status, StartedAt: a.StartedAt.UTC(), DeadlineAt: a.DeadlineAt.UTC(),
		ServerTime: a.ServerTime.UTC(), RemainingSeconds: a.Remaining, Partial: a.Partial, Tasks: make([]ktTaskSummaryJSON, len(a.Tasks))}
	for i, t := range a.Tasks {
		out.Tasks[i] = newKTTaskSummaryJSON(t)
	}
	return out
}

type ktTaskJSON struct {
	questionJSON
	Block             string        `json:"block"`
	Position          int           `json:"position"`
	Selected          []string      `json:"selected"`
	Flagged           bool          `json:"flagged"`
	CalculatorAllowed bool          `json:"calculator_allowed"`
	Listen            *ktListenJSON `json:"listen"` // вместо Question.listen: со счётчиком прослушиваний
}

type ktListenJSON struct {
	Text      string `json:"text"`
	Lang      string `json:"lang"`
	PlaysLeft int    `json:"plays_left"`
	MaxPlays  int    `json:"max_plays"`
}

type ktAnswerJSON struct {
	Task             ktTaskSummaryJSON `json:"task"`
	RemainingSeconds int               `json:"remaining_seconds"`
}

type ktResultJSON struct {
	AttemptID        string                  `json:"attempt_id"`
	Track            string                  `json:"track"`
	Total            int                     `json:"total"`
	MaxPoints        int                     `json:"max_points"`
	PassPoints       int                     `json:"pass_points"`
	Partial          bool                    `json:"partial"`
	Passed           bool                    `json:"passed"`
	Blocks           []ktBlockResultJSON     `json:"blocks"`
	PreviousTotal    *int                    `json:"previous_total"`
	TimeSpentSeconds int                     `json:"time_spent_seconds"`
	XPAwarded        int                     `json:"xp_awarded"`
	Achievements     []achievementUnlockJSON `json:"achievements"`
}

type ktBlockResultJSON struct {
	Block     string `json:"block"`
	Title     string `json:"title"`
	Score     int    `json:"score"`
	Max       int    `json:"max"`
	Threshold int    `json:"threshold"`
	Passed    bool   `json:"passed"`
	Partial   bool   `json:"partial"`
}

type ktReviewJSON struct {
	AttemptID string             `json:"attempt_id"`
	Items     []ktReviewItemJSON `json:"items"`
}

type ktReviewItemJSON struct {
	reviewItemJSON
	Block  string `json:"block"`
	Points int    `json:"points"`
}

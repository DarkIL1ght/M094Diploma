package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

const maxSettingsBody = 4 << 10 // SettingsPatch: до восьми коротких полей

// Settings — HTTP-слой настроек (B-09).
type Settings struct {
	svc *profile.Service
	log *slog.Logger
}

// NewSettings создаёт HTTP-слой настроек.
func NewSettings(svc *profile.Service, log *slog.Logger) *Settings {
	return &Settings{svc: svc, log: log}
}

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Settings) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	mux.Handle("/api/me/settings", Methods{http.MethodPatch: require(middleware.RequireJSON(http.HandlerFunc(h.patch)))})
}

// patch: PATCH /api/me/settings.
func (h *Settings) patch(w http.ResponseWriter, r *http.Request) {
	var body map[string]json.RawMessage
	if !decodeBody(w, r, maxSettingsBody, &body, "Ожидается JSON с настройками") {
		return
	}
	p, field, ok := parsePatch(body)
	if !ok {
		respond.Err(w, http.StatusBadRequest, "bad_request", "Неверное поле "+strconv.Quote(field))
		return
	}
	sess, _ := SessionFrom(r.Context())
	st, err := h.svc.UpdateSettings(r.Context(), sess.ID, p)
	var bad *profile.InvalidError
	switch {
	case errors.As(err, &bad):
		respond.Err(w, http.StatusBadRequest, "bad_request", bad.Message)
	case errors.Is(err, profile.ErrLocked):
		respond.Err(w, http.StatusConflict, "cosmetic_locked", "Этот предмет ещё не открыт")
	case err != nil:
		h.log.ErrorContext(r.Context(), "ошибка настроек", "error", err)
		respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
	default:
		respond.JSON(w, http.StatusOK, newSettingsJSON(st))
	}
}

// parsePatch разбирает SettingsPatch. Лишнее поле, неверный тип и null там, где его нет в контракте, — ok = false и имя
// поля. Поля разбираются по одному: так видно разницу между «не передано» и null, который стирает дату и рамку.
func parsePatch(body map[string]json.RawMessage) (p profile.Patch, field string, ok bool) {
	for name, raw := range body {
		null := bytes.Equal(raw, []byte("null"))
		var err error
		switch name {
		case "theme":
			err = json.Unmarshal(raw, &p.Theme)
		case "accent":
			err = json.Unmarshal(raw, &p.Accent)
		case "pattern":
			err = json.Unmarshal(raw, &p.Pattern)
		case "focus_mode":
			err = json.Unmarshal(raw, &p.FocusMode)
		case "onboarded":
			err = json.Unmarshal(raw, &p.Onboarded)
		case "daily_goal":
			var g goalJSON
			err = json.Unmarshal(raw, &g)
			p.Goal = &rewards.Goal{Type: g.Type, Value: g.Value}
		case "avatar_frame":
			var id *string
			err, null = json.Unmarshal(raw, &id), false
			p.AvatarFrame = &id
		case "exam_date":
			var s *string
			var day *time.Time
			if err, null = json.Unmarshal(raw, &s), false; err == nil && s != nil {
				var d time.Time
				d, err = time.Parse(time.DateOnly, *s)
				day = &d
			}
			p.ExamDate = &day
		default:
			return p, name, false
		}
		if err != nil || null {
			return p, name, false
		}
	}
	return p, "", true
}

// Daily — HTTP-слой цели дня, заданий и сундука (B-09).
type Daily struct {
	svc *rewards.Service
	log *slog.Logger
}

// NewDaily создаёт HTTP-слой мотивации на главной.
func NewDaily(svc *rewards.Service, log *slog.Logger) *Daily { return &Daily{svc: svc, log: log} }

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Daily) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	mux.Handle("/api/me/daily", Methods{http.MethodGet: require(http.HandlerFunc(h.get))})
	// без тела, как завершение теста; от чужих сайтов защищает SameSite у cookie сессии
	mux.Handle("/api/me/daily/chest", Methods{http.MethodPost: require(http.HandlerFunc(h.chest))})
}

// get: GET /api/me/daily.
func (h *Daily) get(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	d, err := h.svc.Daily(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := dailyJSON{Goal: goalJSON(d.Goal), Progress: dailyProgressJSON{Value: d.Value(), Percent: d.Percent()},
		Tasks: make([]dailyTaskJSON, len(d.Tasks)),
		Chest: dailyChestJSON{State: d.Chest(), TasksDone: d.TasksDone(), TasksTotal: len(d.Tasks)}}
	for i, t := range d.Tasks {
		out.Tasks[i] = dailyTaskJSON{ID: "dt-" + strconv.Itoa(i+1), Title: t.Title(), Done: t.Done(), XP: t.XP}
	}
	respond.JSON(w, http.StatusOK, out)
}

// chest: POST /api/me/daily/chest.
func (h *Daily) chest(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	reward, err := h.svc.OpenChest(r.Context(), sess.ID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := chestRewardJSON{XP: reward.XP}
	if reward.CosmeticID != "" {
		out.CosmeticID = &reward.CosmeticID
	}
	respond.JSON(w, http.StatusOK, out)
}

func (h *Daily) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, rewards.ErrChestNotReady) {
		respond.Err(w, http.StatusConflict, "chest_not_ready", "Сундук закрыт или уже открыт")
		return
	}
	h.log.ErrorContext(r.Context(), "ошибка мотивации", "error", err)
	respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
}

// Ответы по контракту (api/openapi.yaml): Settings, Daily, ChestReward.

type settingsJSON struct {
	Theme       string   `json:"theme"`
	Accent      string   `json:"accent"`
	Pattern     string   `json:"pattern"`
	AvatarFrame *string  `json:"avatar_frame"`
	FocusMode   bool     `json:"focus_mode"`
	ExamDate    *string  `json:"exam_date"`
	DailyGoal   goalJSON `json:"daily_goal"`
}

type goalJSON struct {
	Type  string `json:"type"`
	Value int    `json:"value"`
}

func newSettingsJSON(s profile.Settings) settingsJSON {
	out := settingsJSON{Theme: s.Theme, Accent: s.Accent, Pattern: s.Pattern, AvatarFrame: s.AvatarFrame,
		FocusMode: s.FocusMode, DailyGoal: goalJSON(s.Goal)}
	if s.ExamDate != nil {
		day := s.ExamDate.Format(time.DateOnly)
		out.ExamDate = &day
	}
	return out
}

type dailyJSON struct {
	Goal     goalJSON          `json:"goal"`
	Progress dailyProgressJSON `json:"progress"`
	Tasks    []dailyTaskJSON   `json:"tasks"`
	Chest    dailyChestJSON    `json:"chest"`
}

type dailyProgressJSON struct {
	Value   int `json:"value"`
	Percent int `json:"percent"`
}

type dailyTaskJSON struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
	XP    int    `json:"xp"`
}

type dailyChestJSON struct {
	State      string `json:"state"`
	TasksDone  int    `json:"tasks_done"`
	TasksTotal int    `json:"tasks_total"`
}

type chestRewardJSON struct {
	XP         int     `json:"xp"`
	CosmeticID *string `json:"cosmetic_id"`
}

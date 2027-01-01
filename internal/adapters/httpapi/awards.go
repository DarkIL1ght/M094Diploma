package httpapi

import (
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

const maxSeenBody = 8 << 10 // до 100 идентификаторов по 36 символов

// uuidRe — идентификатор уведомления (uuid в базе). Неверный — 400, а не ошибка запроса к базе.
var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Awards — HTTP-слой достижений, косметики, уведомлений (B-10) и лиги недели (B-11).
type Awards struct {
	svc *rewards.Service
	log *slog.Logger
}

// NewAwards создаёт HTTP-слой наград.
func NewAwards(svc *rewards.Service, log *slog.Logger) *Awards { return &Awards{svc: svc, log: log} }

// Routes регистрирует маршруты; require пропускает только запросы с действующей сессией (Sessions.Require).
func (h *Awards) Routes(mux *http.ServeMux, require func(http.Handler) http.Handler) {
	mux.Handle("/api/achievements", Methods{http.MethodGet: require(http.HandlerFunc(h.achievements))})
	mux.Handle("/api/cosmetics", Methods{http.MethodGet: require(http.HandlerFunc(h.cosmetics))})
	mux.Handle("/api/notifications", Methods{http.MethodGet: require(http.HandlerFunc(h.notifications))})
	mux.Handle("/api/notifications/seen", Methods{http.MethodPost: require(middleware.RequireJSON(http.HandlerFunc(h.seen)))})
	mux.Handle("/api/league", Methods{http.MethodGet: require(http.HandlerFunc(h.league))})
}

// league: GET /api/league (B-11).
func (h *Awards) league(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	l, err := h.svc.League(r.Context(), sess.ID)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	out := leagueJSON{Name: l.Name, WeekEndsAt: l.WeekEndsAt.UTC().Format(time.RFC3339), PromotionPlaces: l.Promotion,
		DemotionPlaces: l.Demotion, Entries: make([]leagueEntryJSON, len(l.Entries)), Me: leagueMeJSON{Rank: l.Me.Rank, XP: l.Me.XP}}
	for i, e := range l.Entries {
		out.Entries[i] = leagueEntryJSON{Rank: e.Rank, DisplayName: e.DisplayName, XP: e.XP, IsMe: e.IsMe}
	}
	respond.JSON(w, http.StatusOK, out)
}

// achievements: GET /api/achievements.
func (h *Awards) achievements(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	list, err := h.svc.Achievements(r.Context(), sess.ID)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	out := listJSON[achievementJSON]{Items: make([]achievementJSON, len(list))}
	for i, a := range list {
		it := achievementJSON{ID: a.ID, Hidden: a.Secret(), Level: a.Level, MaxLevel: rewards.MaxAchievementLevel}
		if a.Secret() {
			it.Progress = progressJSON{Current: 0, Target: 1} // прогресс выдал бы, за что оно
		} else {
			it.Title, it.Description = &a.Title, &a.Description
			it.Progress.Current, it.Progress.Target = a.Progress(a.Value)
		}
		if a.UnlockedAt != nil {
			at := a.UnlockedAt.UTC().Format(time.RFC3339)
			it.UnlockedAt = &at
		}
		out.Items[i] = it
	}
	respond.JSON(w, http.StatusOK, out)
}

// cosmetics: GET /api/cosmetics.
func (h *Awards) cosmetics(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	list, err := h.svc.Cosmetics(r.Context(), sess.ID)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	out := listJSON[cosmeticJSON]{Items: make([]cosmeticJSON, len(list))}
	for i, c := range list {
		it := cosmeticJSON{ID: c.ID, Type: c.Type(), Title: c.Title, Unlocked: c.Unlocked, Selected: c.Selected}
		if !c.Unlocked {
			hint := c.Hint()
			it.UnlockHint = &hint
		}
		out.Items[i] = it
	}
	respond.JSON(w, http.StatusOK, out)
}

// notifications: GET /api/notifications.
func (h *Awards) notifications(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFrom(r.Context())
	list, err := h.svc.Notifications(r.Context(), sess.ID)
	if err != nil {
		h.internal(w, r, err)
		return
	}
	out := listJSON[notificationJSON]{Items: make([]notificationJSON, len(list))}
	for i, n := range list {
		it := notificationJSON{ID: n.ID, Type: n.Type, CreatedAt: n.CreatedAt.UTC().Format(time.RFC3339)}
		switch n.Type {
		case rewards.NoteXP:
			it.XP = &n.XP
		case rewards.NoteLevelUp:
			it.XP, it.Level = &n.XP, &n.Level
		case rewards.NoteAchievement:
			u := achievementUnlockJSON{ID: n.Achievement.ID, Title: n.Achievement.Title(), Level: n.Achievement.Level}
			it.Achievement = &u
		case rewards.NoteCosmeticUnlocked:
			it.CosmeticID = &n.CosmeticID
		}
		out.Items[i] = it
	}
	respond.JSON(w, http.StatusOK, out)
}

// seen: POST /api/notifications/seen.
func (h *Awards) seen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs *[]string `json:"ids"`
	}
	if !decodeBody(w, r, maxSeenBody, &body, "Ожидается JSON с ids") {
		return
	}
	if body.IDs == nil || len(*body.IDs) > rewards.MaxSeenIDs {
		respond.Err(w, http.StatusBadRequest, "bad_request", "ids — массив, не больше 100 идентификаторов")
		return
	}
	for _, id := range *body.IDs {
		if !uuidRe.MatchString(id) {
			respond.Err(w, http.StatusBadRequest, "bad_request", "Неверный идентификатор уведомления")
			return
		}
	}
	sess, _ := SessionFrom(r.Context())
	if err := h.svc.MarkSeen(r.Context(), sess.ID, *body.IDs); err != nil {
		h.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Awards) internal(w http.ResponseWriter, r *http.Request, err error) {
	h.log.ErrorContext(r.Context(), "ошибка наград", "error", err)
	respond.Err(w, http.StatusInternalServerError, "internal", "Внутренняя ошибка сервера")
}

// unlocksJSON — достижения в итоге теста и КТ; пустой список, а не null.
func unlocksJSON(us []rewards.Unlock) []achievementUnlockJSON {
	out := make([]achievementUnlockJSON, len(us))
	for i, u := range us {
		out[i] = achievementUnlockJSON{ID: u.ID, Title: u.Title(), Level: u.Level}
	}
	return out
}

// Ответы по контракту (api/openapi.yaml): Achievement, AchievementUnlock, Cosmetic, Notification.

type listJSON[T any] struct {
	Items []T `json:"items"`
}

type achievementUnlockJSON struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Level int    `json:"level"`
}

type progressJSON struct {
	Current int `json:"current"`
	Target  int `json:"target"`
}

type achievementJSON struct {
	ID          string       `json:"id"`
	Hidden      bool         `json:"hidden"`
	Title       *string      `json:"title"`
	Description *string      `json:"description"`
	Level       int          `json:"level"`
	MaxLevel    int          `json:"max_level"`
	Progress    progressJSON `json:"progress"`
	UnlockedAt  *string      `json:"unlocked_at"`
}

type cosmeticJSON struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"`
	Title      string  `json:"title"`
	Unlocked   bool    `json:"unlocked"`
	Selected   bool    `json:"selected"`
	UnlockHint *string `json:"unlock_hint"`
}

type notificationJSON struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	CreatedAt   string                 `json:"created_at"`
	XP          *int                   `json:"xp,omitempty"`
	Level       *int                   `json:"level,omitempty"`
	Achievement *achievementUnlockJSON `json:"achievement,omitempty"`
	CosmeticID  *string                `json:"cosmetic_id,omitempty"`
}

type leagueEntryJSON struct {
	Rank        int    `json:"rank"`
	DisplayName string `json:"display_name"`
	XP          int    `json:"xp"`
	IsMe        bool   `json:"is_me"`
}

type leagueMeJSON struct {
	Rank int `json:"rank"`
	XP   int `json:"xp"`
}

type leagueJSON struct {
	Name            string            `json:"name"`
	WeekEndsAt      string            `json:"week_ends_at"`
	PromotionPlaces int               `json:"promotion_places"`
	DemotionPlaces  int               `json:"demotion_places"`
	Entries         []leagueEntryJSON `json:"entries"`
	Me              leagueMeJSON      `json:"me"`
}

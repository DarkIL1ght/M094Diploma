// Package httpapi — HTTP-слой: маршрутизация, общие обёртки и запуск сервера.
// Контракт методов — api/openapi.yaml; обработчики подключаются сюда по мере появления сценариев.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/middleware"
	"github.com/DarkIL1ght/M094Diploma/internal/adapters/httpapi/respond"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/practice"
	"github.com/DarkIL1ght/M094Diploma/internal/app/profile"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
	"github.com/DarkIL1ght/M094Diploma/internal/app/session"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

// Deps — зависимости HTTP-слоя. Пустое поле отключает соответствующие маршруты.
type Deps struct {
	Sessions   *session.Service  // анонимные сессии (B-03)
	Study      *study.Service    // «Учёба» (B-05); работает только вместе с сессиями
	Quiz       *quiz.Service     // тесты (B-06); работает только вместе с сессиями
	Practice   *practice.Service // «Практика» (B-07); работает только вместе с сессиями
	KT         *kt.Service       // пробный КТ (B-08); работает только вместе с сессиями
	Profile    *profile.Service  // XP, серия и настройки в профиле (B-09); без него /api/me отдаёт значения нового пользователя
	Rewards    *rewards.Service  // цель дня, задания, сундук (B-09), достижения, косметика и уведомления (B-10); только с сессиями
	TrustProxy bool              // доверять X-Forwarded-* от обратного прокси
}

// NewRouter собирает обработчик сервера. Порядок обёрток снаружи внутрь: идентификатор запроса,
// журнал, перехват паник. Паника становится 500 внутри журнала, поэтому в нём виден настоящий код.
func NewRouter(log *slog.Logger, d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/healthz", Methods{http.MethodGet: http.HandlerFunc(healthz)})
	if d.Sessions != nil {
		sessions := NewSessions(d.Sessions, d.Profile, log, d.TrustProxy)
		sessions.Routes(mux)
		if d.Study != nil {
			NewStudy(d.Study, log).Routes(mux, sessions.Require)
		}
		if d.Quiz != nil {
			NewTests(d.Quiz, log).Routes(mux, sessions.Require)
		}
		if d.Practice != nil {
			NewPractice(d.Practice, log).Routes(mux, sessions.Require)
		}
		if d.KT != nil {
			NewKT(d.KT, log).Routes(mux, sessions.Require)
		}
		if d.Profile != nil {
			NewSettings(d.Profile, log).Routes(mux, sessions.Require)
		}
		if d.Rewards != nil {
			NewDaily(d.Rewards, log).Routes(mux, sessions.Require)
			NewAwards(d.Rewards, log).Routes(mux, sessions.Require)
		}
	}
	mux.HandleFunc("/", notFound) // всё, что не нашлось: JSON по контракту вместо текста

	return wrap(mux, log)
}

// wrap надевает общие обёртки на обработчик.
func wrap(h http.Handler, log *slog.Logger) http.Handler {
	h = middleware.Recover(log)(h)
	h = middleware.AccessLog(log, "/healthz")(h)
	return middleware.RequestID(h)
}

// healthz — проверка живости для Docker, мониторинга и CI: процесс принимает запросы.
// Готовность базы появится вместе со слоем хранилища; здесь она не проверяется намеренно:
// упавшая база не должна приводить к перезапуску самого сервера.
func healthz(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	respond.Err(w, http.StatusNotFound, "not_found", "Не найдено")
}

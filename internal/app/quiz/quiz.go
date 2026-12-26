// Package quiz — тесты (B-06): подбор вопросов, ответы по ходу теста, итог и разбор. Пока работает режим
// «тест по теме»; работа над ошибками и смешанный тест — B-07, XP и уровни за тест — геймификация (B-09).
package quiz

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"time"
)

const (
	// TopicTestSize — вопросов в тесте по теме; в теме меньше — берутся все.
	TopicTestSize = 10
	// RequiredStreak — сколько раз подряд нужно верно ответить на вопрос, чтобы он ушёл из «ошибок»
	// (required_streak в GET /api/practice/mistakes).
	RequiredStreak = 2
	// MaxSelected — больше вариантов выбрать нельзя (AnswerBody.selected, maxItems).
	MaxSelected = 8
)

// Режимы теста — TestCreate.mode.
const (
	ModeTopic    = "topic"
	ModeMistakes = "mistakes"
	ModeMixed    = "mixed"
)

// Статусы теста.
const (
	Active   = "active"
	Finished = "finished"
)

var (
	// ErrNotFound — нет такой темы, теста (или он чужой) или вопроса в тесте.
	ErrNotFound = errors.New("не найдено")
	// ErrNoQuestions — подобрать нечего: в теме нет действующих вопросов.
	ErrNoQuestions = errors.New("нет вопросов")
	// ErrFinished — тест уже завершён, ответы не принимаются.
	ErrFinished = errors.New("тест завершён")
	// ErrNotFinished — разбор доступен только после завершения.
	ErrNotFinished = errors.New("тест не завершён")
	// ErrUnsupportedMode — режим из контракта, который появится в B-07.
	ErrUnsupportedMode = errors.New("режим пока не поддерживается")
)

// InvalidError — запрос не прошёл проверку; Message показывается пользователю (400 bad_request).
type InvalidError struct{ Message string }

func (e *InvalidError) Error() string { return e.Message }

func invalid(msg string) error { return &InvalidError{Message: msg} }

// Option — вариант ответа без признака верности: его не видно, пока тест идёт.
type Option struct {
	ID, TextMD string
}

// Question — вопрос, как его видит проходящий тест. ID — ext_id; TopicID "" — вопрос без темы.
// Поля Code*, Shared*, Listen* пустые, если у вопроса этого нет.
type Question struct {
	ID, Subject, TopicID, Kind, TextMD string
	CodeLang, CodeSource               string
	SharedID, SharedBodyMD             string
	ListenText, ListenLang             string
	Options                            []Option
}

// Attempt — тест: вопросы в порядке показа и выбранные ответы (вопрос → ext_id вариантов, без ответа — нет ключа).
type Attempt struct {
	ID, Mode, Title, Status string
	StartedAt               time.Time
	Questions               []Question
	Answers                 map[string][]string
}

// Candidate — действующий вопрос темы для подбора. Answered — сколько раз пользователь уже на него отвечал.
type Candidate struct {
	ID       string
	SharedID string
	Answered int
}

// NewAttempt — что сохранить при создании теста.
type NewAttempt struct {
	Mode, TopicID, Title string
	QuestionIDs          []string // в порядке показа
	StartedAt            time.Time
}

// AnswerTarget — вопрос теста, на который отвечают: вид и ext_id вариантов (для проверки ответа).
type AnswerTarget struct {
	Kind      string
	OptionIDs []string
}

// Result — итог теста. XP, уровень и достижения — B-09/B-10, пока XP = 0.
type Result struct {
	AttemptID     string
	Correct       int
	Total         int
	StartedAt     time.Time
	FinishedAt    time.Time
	XPAwarded     int
	MistakesAdded int
}

// Accuracy — доля верных.
func (r Result) Accuracy() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Correct) / float64(r.Total)
}

// Seconds — сколько шёл тест.
func (r Result) Seconds() int { return int(r.FinishedAt.Sub(r.StartedAt) / time.Second) }

// ReviewItem — вопрос в разборе: ответ пользователя, верные варианты и пояснение. SectionID "" — урока нет.
type ReviewItem struct {
	Number        int
	Question      Question
	Selected      []string
	Correct       []string
	IsCorrect     bool
	ExplanationMD string
	SectionID     string
}

// Store — хранение тестов. Идентификаторы вопросов и вариантов — ext_id, тестов — непрозрачные строки;
// тест другой сессии неотличим от несуществующего (ErrNotFound).
type Store interface {
	// TopicTitle — название действующей темы; иначе ErrNotFound.
	TopicTitle(ctx context.Context, topicID string) (string, error)
	// Candidates — действующие вопросы темы.
	Candidates(ctx context.Context, sessionID, topicID string) ([]Candidate, error)
	// Create сохраняет тест. Если у сессии уже есть незавершённый тест того же режима и темы, новый не создаётся:
	// возвращается id того, created = false.
	Create(ctx context.Context, sessionID string, a NewAttempt) (id string, created bool, err error)
	// ActiveID — незавершённый тест режима и темы; "" — такого нет.
	ActiveID(ctx context.Context, sessionID, mode, topicID string) (string, error)
	Attempt(ctx context.Context, sessionID, attemptID string) (Attempt, error)
	// AnswerTarget — вид и варианты одного вопроса теста, без чтения всего теста. ErrNotFound — нет теста или вопроса
	// в нём, ErrFinished — тест завершён (проверяется раньше вопроса).
	AnswerTarget(ctx context.Context, sessionID, attemptID, questionID string) (AnswerTarget, error)
	// SaveAnswer заменяет ответ на вопрос (пустой selected — ответа нет). ErrNotFound — нет теста или вопроса в нём,
	// ErrFinished — тест завершён.
	SaveAnswer(ctx context.Context, sessionID, attemptID, questionID string, selected []string) error
	// Finish проверяет ответы (Correct), обновляет счётчики ответов и «ошибки» (RequiredStreak) и сохраняет итог —
	// всё атомарно. Повторный вызов возвращает сохранённый итог и ничего не меняет.
	Finish(ctx context.Context, sessionID, attemptID string, now time.Time) (Result, error)
	// Review — разбор завершённого теста по порядку вопросов; ErrNotFinished — тест идёт.
	Review(ctx context.Context, sessionID, attemptID string) ([]ReviewItem, error)
}

// Correct — ответ верный, если выбраны ровно верные варианты. Пустой ответ неверный.
func Correct(selected, correct []string) bool {
	if len(selected) == 0 || len(selected) != len(correct) {
		return false
	}
	for _, c := range correct {
		if !slices.Contains(selected, c) {
			return false
		}
	}
	return true
}

// InMistakes — вопрос в «ошибках»: ошибки были, а верных ответов подряд меньше RequiredStreak.
func InMistakes(answered, correct, streak int) bool {
	return answered > correct && streak < RequiredStreak
}

// Service — сценарии тестов.
type Service struct {
	store Store
	now   func() time.Time
}

// New создаёт сервис.
func New(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// CreateRequest — TestCreate. Для темы нужен только TopicID.
type CreateRequest struct {
	Mode, TopicID string
}

// Create начинает тест или возвращает незавершённый того же режима и темы (created = false).
func (s *Service) Create(ctx context.Context, sessionID string, req CreateRequest) (Attempt, bool, error) {
	switch req.Mode {
	case ModeTopic:
	case ModeMistakes, ModeMixed:
		return Attempt{}, false, ErrUnsupportedMode
	default:
		return Attempt{}, false, invalid("mode — topic, mistakes или mixed")
	}
	if req.TopicID == "" {
		return Attempt{}, false, invalid("Для теста по теме нужен topic_id")
	}
	title, err := s.store.TopicTitle(ctx, req.TopicID)
	if err != nil {
		return Attempt{}, false, err
	}
	// незавершённый тест продолжается, даже если вопросы темы с тех пор поменялись
	if id, err := s.store.ActiveID(ctx, sessionID, req.Mode, req.TopicID); err != nil {
		return Attempt{}, false, err
	} else if id != "" {
		a, err := s.store.Attempt(ctx, sessionID, id)
		return a, false, err
	}
	cands, err := s.store.Candidates(ctx, sessionID, req.TopicID)
	if err != nil {
		return Attempt{}, false, err
	}
	ids := s.pick(cands, TopicTestSize)
	if len(ids) == 0 {
		return Attempt{}, false, ErrNoQuestions
	}
	id, created, err := s.store.Create(ctx, sessionID, NewAttempt{
		Mode: req.Mode, TopicID: req.TopicID, Title: "Тест по теме «" + title + "»", QuestionIDs: ids, StartedAt: s.now(),
	})
	if err != nil {
		return Attempt{}, false, err
	}
	a, err := s.store.Attempt(ctx, sessionID, id)
	return a, created, err
}

// pick подбирает n вопросов: сначала те, на которые пользователь отвечал реже (новые вопросы раньше повторов),
// среди равных — случайно (rand.Shuffle из math/rand/v2 безопасен для параллельных запросов, в отличие от
// своего *rand.Rand). Вопросы с общим материалом (текст, таблица) идут подряд, группа — на месте первого
// своего вопроса, чтобы материал не приходилось перечитывать.
func (s *Service) pick(cands []Candidate, n int) []string {
	cands = slices.Clone(cands)
	rand.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
	slices.SortStableFunc(cands, func(a, b Candidate) int { return a.Answered - b.Answered })
	// группа целиком не подтягивается: в теме бывает и по сотне вопросов к одной таблице, поэтому из группы
	// в тест попадает столько вопросов, сколько выпало при подборе (иногда один)
	cands = cands[:min(n, len(cands))]

	groupAt := map[string]int{} // материал → номер группы по первому вопросу
	group := make([]int, len(cands))
	for i, c := range cands {
		group[i] = i
		if c.SharedID == "" {
			continue
		}
		if g, ok := groupAt[c.SharedID]; ok {
			group[i] = g
		} else {
			groupAt[c.SharedID] = i
		}
	}
	order := make([]int, len(cands))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return group[a] - group[b] })
	ids := make([]string, len(order))
	for i, k := range order {
		ids[i] = cands[k].ID
	}
	return ids
}

// Get — тест для продолжения после перезагрузки страницы.
func (s *Service) Get(ctx context.Context, sessionID, attemptID string) (Attempt, error) {
	return s.store.Attempt(ctx, sessionID, attemptID)
}

// Answer сохраняет ответ на вопрос. Варианты должны быть из этого вопроса, без повторов; для single — не больше одного.
func (s *Service) Answer(ctx context.Context, sessionID, attemptID, questionID string, selected []string) error {
	if len(selected) > MaxSelected {
		return invalid("Слишком много вариантов")
	}
	t, err := s.store.AnswerTarget(ctx, sessionID, attemptID, questionID)
	if err != nil {
		return err
	}
	if t.Kind == "single" && len(selected) > 1 {
		return invalid("В этом вопросе один ответ")
	}
	for k, id := range selected {
		if !slices.Contains(t.OptionIDs, id) {
			return invalid("Нет такого варианта ответа")
		}
		if slices.Contains(selected[:k], id) {
			return invalid("Вариант выбран дважды")
		}
	}
	return s.store.SaveAnswer(ctx, sessionID, attemptID, questionID, selected)
}

// Finish завершает тест и возвращает итог; повторный вызов — тот же итог.
func (s *Service) Finish(ctx context.Context, sessionID, attemptID string) (Result, error) {
	return s.store.Finish(ctx, sessionID, attemptID, s.now())
}

// Review — разбор завершённого теста; onlyMistakes — только неверные ответы.
func (s *Service) Review(ctx context.Context, sessionID, attemptID string, onlyMistakes bool) ([]ReviewItem, error) {
	items, err := s.store.Review(ctx, sessionID, attemptID)
	if err != nil || !onlyMistakes {
		return items, err
	}
	return slices.DeleteFunc(items, func(it ReviewItem) bool { return it.IsCorrect }), nil
}

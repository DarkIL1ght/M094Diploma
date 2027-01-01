// Package quiz — тесты: подбор вопросов, ответы по ходу теста, итог и разбор. Режимы: тест по теме (B-06), работа над
// ошибками и смешанный тест (B-07). XP за тест — правила геймификации rewards (B-09).
package quiz

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
	"github.com/DarkIL1ght/M094Diploma/internal/app/study"
)

const (
	// TopicTestSize — вопросов в тесте по теме; в теме меньше — берутся все.
	TopicTestSize = 10
	// RequiredStreak — сколько раз подряд нужно верно ответить на вопрос, чтобы он ушёл из «ошибок»
	// (required_streak в GET /api/practice/mistakes).
	RequiredStreak = 2
	// MixedTestSize — вопросов в смешанном тесте, если count не задан.
	MixedTestSize = 10
	// MaxMistakes — больше вопросов в работу над ошибками не попадает, даже если ошибок или count больше.
	MaxMistakes = 30
	// MaxCount — наибольший count (TestCreate.count).
	MaxCount = 50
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
	// ErrNoQuestions — подобрать нечего: в теме или предметах нет действующих вопросов, в «ошибках» пусто.
	ErrNoQuestions = errors.New("нет вопросов")
	// ErrFinished — тест уже завершён, ответы не принимаются.
	ErrFinished = errors.New("тест завершён")
	// ErrNotFinished — разбор доступен только после завершения.
	ErrNotFinished = errors.New("тест не завершён")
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

// Candidate — действующий вопрос для подбора. Answered и Correct — сколько раз пользователь на него отвечал и сколько
// раз верно. TopicID "" — вопрос без темы. Kind — single или multiple.
type Candidate struct {
	ID, SharedID, Subject, TopicID, Kind string
	Answered, Correct                    int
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

// Result — итог теста. XPAwarded — за сам тест (rewards.TestFinished); XPBefore и XPAfter — весь XP пользователя до и после
// завершения, вместе с заданиями дня, которые этот тест выполнил: по ним считается уровень. Achievements — достижения,
// полученные или поднятые этим тестом (B-10).
type Result struct {
	AttemptID     string
	Correct       int
	Total         int
	StartedAt     time.Time
	FinishedAt    time.Time
	XPAwarded     int
	XPBefore      int
	XPAfter       int
	MistakesAdded int
	Achievements  []rewards.Unlock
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
	// SubjectCandidates — действующие вопросы предметов, включая вопросы без темы.
	SubjectCandidates(ctx context.Context, sessionID string, subjects []string) ([]Candidate, error)
	// MistakeCandidates — действующие вопросы в «ошибках» (InMistakes); первыми те, на которые не отвечали дольше всего.
	MistakeCandidates(ctx context.Context, sessionID string) ([]Candidate, error)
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
	// Finish проверяет ответы (Correct), обновляет счётчики ответов и «ошибки» (RequiredStreak), начисляет XP и сохраняет
	// итог — всё атомарно. Повторный вызов возвращает сохранённый итог и ничего не меняет.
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

// CreateRequest — TestCreate. TopicID — только для ModeTopic; Subjects (пусто — все) и WeakBias — только для ModeMixed;
// Count (nil — по умолчанию) — для ModeMistakes и ModeMixed.
type CreateRequest struct {
	Mode, TopicID string
	Subjects      []string
	Count         *int
	WeakBias      bool
}

// Create начинает тест или возвращает незавершённый того же режима и темы (created = false). Настройки нового запроса
// к незавершённому тесту не применяются.
func (s *Service) Create(ctx context.Context, sessionID string, req CreateRequest) (Attempt, bool, error) {
	req, err := req.normalize()
	if err != nil {
		return Attempt{}, false, err
	}
	title, err := s.title(ctx, req)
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
	ids, err := s.pick(ctx, sessionID, req)
	if err != nil {
		return Attempt{}, false, err
	}
	if len(ids) == 0 {
		return Attempt{}, false, ErrNoQuestions
	}
	id, created, err := s.store.Create(ctx, sessionID, NewAttempt{
		Mode: req.Mode, TopicID: req.TopicID, Title: title, QuestionIDs: ids, StartedAt: s.now(),
	})
	if err != nil {
		return Attempt{}, false, err
	}
	a, err := s.store.Attempt(ctx, sessionID, id)
	return a, created, err
}

// normalize проверяет запрос и подставляет значения по умолчанию; поля чужого режима отбрасываются.
func (r CreateRequest) normalize() (CreateRequest, error) {
	switch r.Mode {
	case ModeTopic:
		if r.TopicID == "" {
			return r, invalid("Для теста по теме нужен topic_id")
		}
		return CreateRequest{Mode: r.Mode, TopicID: r.TopicID}, nil
	case ModeMistakes, ModeMixed:
	default:
		return r, invalid("mode — topic, mistakes или mixed")
	}

	n := MixedTestSize
	if r.Mode == ModeMistakes {
		n = MaxMistakes
	}
	if r.Count != nil {
		if n = *r.Count; n < 1 || n > MaxCount {
			return r, invalid("count — от 1 до 50")
		}
	}
	if r.Mode == ModeMistakes {
		n = min(n, MaxMistakes)
		return CreateRequest{Mode: r.Mode, Count: &n}, nil
	}
	var subjects []string
	for _, id := range r.Subjects {
		if !slices.Contains(content.Subjects, id) {
			return r, invalid("Нет такого предмета")
		}
		if !slices.Contains(subjects, id) {
			subjects = append(subjects, id)
		}
	}
	if len(subjects) == 0 {
		subjects = content.Subjects
	}
	return CreateRequest{Mode: r.Mode, Subjects: subjects, Count: &n, WeakBias: r.WeakBias}, nil
}

func (s *Service) title(ctx context.Context, req CreateRequest) (string, error) {
	switch req.Mode {
	case ModeMistakes:
		return "Работа над ошибками", nil
	case ModeMixed:
		return "Смешанный тест", nil
	}
	title, err := s.store.TopicTitle(ctx, req.TopicID)
	return "Тест по теме «" + title + "»", err
}

// pick подбирает вопросы для нового теста в порядке показа.
func (s *Service) pick(ctx context.Context, sessionID string, req CreateRequest) ([]string, error) {
	switch req.Mode {
	case ModeMistakes:
		cands, err := s.store.MistakeCandidates(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		cands = cands[:min(*req.Count, len(cands))]
		shuffle(cands)
		return Grouped(cands), nil
	case ModeMixed:
		cands, err := s.store.SubjectCandidates(ctx, sessionID, req.Subjects)
		if err != nil {
			return nil, err
		}
		cands = pickMixed(cands, *req.Count, req.WeakBias)
		shuffle(cands)
		return Grouped(cands), nil
	}
	cands, err := s.store.Candidates(ctx, sessionID, req.TopicID)
	if err != nil {
		return nil, err
	}
	FreshFirst(cands)
	// группа целиком не подтягивается: в теме бывает и по сотне вопросов к одной таблице, поэтому из группы
	// в тест попадает столько вопросов, сколько выпало при подборе (иногда один)
	return Grouped(cands[:min(TopicTestSize, len(cands))]), nil
}

// shuffle перемешивает вопросы. rand.Shuffle из math/rand/v2 безопасен для параллельных запросов, в отличие от
// своего *rand.Rand.
func shuffle(cands []Candidate) {
	rand.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
}

// FreshFirst ставит первыми вопросы, на которые пользователь отвечал реже (новые раньше повторов); среди равных — случайно.
func FreshFirst(cands []Candidate) {
	shuffle(cands)
	slices.SortStableFunc(cands, func(a, b Candidate) int { return a.Answered - b.Answered })
}

// pickMixed выбирает n вопросов поровну из предметов (spread), внутри предмета — FreshFirst. С weakBias не меньше
// половины — из слабых тем, пока в них хватает вопросов.
func pickMixed(cands []Candidate, n int, weakBias bool) []Candidate {
	FreshFirst(cands)
	var chosen []Candidate
	if weakBias {
		weak := weakTopics(cands)
		var fromWeak, other []Candidate
		for _, c := range cands {
			if weak[c.TopicID] {
				fromWeak = append(fromWeak, c)
			} else {
				other = append(other, c)
			}
		}
		var left []Candidate
		chosen, left = spread(fromWeak, (n+1)/2)
		cands = append(other, left...) // оставшиеся из слабых тем — после остальных вопросов своего предмета
	}
	more, _ := spread(cands, n-len(chosen))
	return append(chosen, more...)
}

// weakTopics — темы с точностью ниже порога, как в «карте дыр» (study.Answers.Weak). Вопросы без темы не считаются.
func weakTopics(cands []Candidate) map[string]bool {
	answers := map[string]study.Answers{}
	for _, c := range cands {
		a := answers[c.TopicID]
		a.Answered += c.Answered
		a.Correct += c.Correct
		answers[c.TopicID] = a
	}
	weak := map[string]bool{}
	for id, a := range answers {
		weak[id] = id != "" && a.Weak()
	}
	return weak
}

// spread берёт n вопросов по одному из каждого предмета по кругу, сохраняя порядок внутри предмета: поровну, а не
// пропорционально числу вопросов (английских втрое больше остальных). Предмет кончился — добор из других.
// Возвращает выбранные и оставшиеся.
func spread(cands []Candidate, n int) (chosen, left []Candidate) {
	bySubject := map[string][]Candidate{}
	var subjects []string
	for _, c := range cands {
		if _, ok := bySubject[c.Subject]; !ok {
			subjects = append(subjects, c.Subject)
		}
		bySubject[c.Subject] = append(bySubject[c.Subject], c)
	}
	// кому достанется лишний вопрос, когда n не делится поровну, — случайно
	rand.Shuffle(len(subjects), func(i, j int) { subjects[i], subjects[j] = subjects[j], subjects[i] })
	n = min(n, len(cands))
	for len(chosen) < n {
		for _, id := range subjects {
			if q := bySubject[id]; len(q) > 0 && len(chosen) < n {
				chosen, bySubject[id] = append(chosen, q[0]), q[1:]
			}
		}
	}
	for _, id := range subjects {
		left = append(left, bySubject[id]...)
	}
	return chosen, left
}

// Grouped — id вопросов в порядке показа: вопросы с общим материалом (текст, таблица) идут подряд, группа — на месте
// первого своего вопроса, чтобы материал не приходилось перечитывать.
func Grouped(cands []Candidate) []string {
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
	t, err := s.store.AnswerTarget(ctx, sessionID, attemptID, questionID)
	if err != nil {
		return err
	}
	if err := CheckSelected(t, selected); err != nil {
		return err
	}
	return s.store.SaveAnswer(ctx, sessionID, attemptID, questionID, selected)
}

// CheckSelected проверяет выбранные варианты: они из этого вопроса, без повторов, для single — не больше одного.
// Ошибка — *InvalidError.
func CheckSelected(t AnswerTarget, selected []string) error {
	if len(selected) > MaxSelected {
		return invalid("Слишком много вариантов")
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
	return nil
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

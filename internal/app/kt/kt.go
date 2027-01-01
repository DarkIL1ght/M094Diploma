// Package kt — пробный КТ (B-08): вариант по формату направления, серверный таймер, ответы, баллы и пороги, разбор.
// Формат — content/exam_config.json (Config). XP за КТ — правила геймификации rewards (B-09), достижения — B-10.
package kt

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/rewards"
)

// Статусы попытки. Expired — время вышло, попытку завершил сервер.
const (
	Active   = "active"
	Finished = "finished"
	Expired  = "expired"
)

var (
	// ErrNotFound — нет такой попытки (или она чужая), задания в ней или аудирования в задании.
	ErrNotFound = errors.New("не найдено")
	// ErrNoQuestions — вариант собрать не из чего: действующих вопросов нет.
	ErrNoQuestions = errors.New("нет вопросов")
	// ErrFinished — попытка завершена, менять ответы нельзя.
	ErrFinished = errors.New("попытка завершена")
	// ErrExpired — время вышло, менять ответы нельзя.
	ErrExpired = errors.New("время вышло")
	// ErrNotFinished — итог и разбор доступны только после завершения.
	ErrNotFinished = errors.New("попытка не завершена")
	// ErrListenLimit — прослушиваний больше нет.
	ErrListenLimit = errors.New("прослушиваний больше нет")
)

// ActiveError — новую попытку начать нельзя: есть незавершённая AttemptID.
type ActiveError struct{ AttemptID string }

func (e *ActiveError) Error() string {
	return "есть незавершённая попытка " + e.AttemptID
}

// Attempt — попытка. FinishedAt, Total и Passed заполнены после завершения.
type Attempt struct {
	ID, Track, Status     string
	StartedAt, DeadlineAt time.Time
	FinishedAt            time.Time
	Total, MaxPoints      int
	Passed                bool
}

// Remaining — сколько секунд осталось. Округляется вверх: иначе таймер в браузере дошёл бы до нуля раньше серверного
// и запросил итог, пока попытка ещё идёт.
func (a Attempt) Remaining(now time.Time) int {
	left := a.DeadlineAt.Sub(now)
	if a.Status != Active || left <= 0 {
		return 0
	}
	return int((left + time.Second - 1) / time.Second)
}

// TaskState — задание в сетке. ID — ext_id вопроса: в варианте вопрос не повторяется.
type TaskState struct {
	ID, Block         string
	Position          int // сквозной номер в варианте
	Answered, Flagged bool
}

// Task — задание с текстом. Plays — сколько раз уже прослушано.
type Task struct {
	TaskState
	Question quiz.Question
	Selected []string
	Plays    int
}

// Answer — что изменить в задании; nil — не менять.
type Answer struct {
	Selected *[]string
	Flagged  *bool
}

// ListItem — попытка в истории. Partial заполняет сервис.
type ListItem struct {
	Attempt
	Answered, Tasks int
	Partial         bool
}

// NewAttempt — что сохранить при начале попытки. MaxPoints — максимум за QuestionIDs, BlockPoints — баллы за задание
// по блокам: по ним хранилище пересчитывает максимум, если часть вопросов пропущена.
type NewAttempt struct {
	Track                 string
	QuestionIDs           []string // в порядке показа
	StartedAt, DeadlineAt time.Time
	MaxPoints             int
	BlockPoints           map[string]int
}

// Answered — ответ на задание для проверки.
type Answered struct {
	Block             string
	Selected, Correct []string
}

// Outcome — итог проверки. Points и Full — по заданиям в том же порядке; Full — полный балл.
type Outcome struct {
	Points []int
	Full   []bool
	Total  int
	Passed bool
}

// Grade проверяет ответы попытки направления track.
type Grade func(track string, tasks []Answered) Outcome

// Scores — набранные баллы завершённой попытки: ByBlock — баллы по блокам, Tasks — сколько в блоках заданий. Previous —
// сумма в предыдущей завершённой попытке направления. XPAwarded — XP за попытку (rewards.KTFinished).
type Scores struct {
	Attempt
	ByBlock      map[string]int
	Tasks        map[string]int
	Previous     *int
	XPAwarded    int
	Achievements []rewards.Unlock // полученные или поднятые этой попыткой (B-10)
}

// ReviewItem — задание в разборе; Number — номер в блоке, SectionID "" — урока нет.
type ReviewItem struct {
	Block         string
	Number        int
	Question      quiz.Question
	Selected      []string
	Correct       []string
	Points        int
	IsCorrect     bool
	ExplanationMD string
	SectionID     string
}

// Store — хранение попыток. Чужая попытка неотличима от несуществующей (ErrNotFound).
type Store interface {
	// Candidates — действующие вопросы предметов, внутри предмета по порядку тем.
	Candidates(ctx context.Context, sessionID string, subjects []string) ([]quiz.Candidate, error)
	// Active — незавершённая попытка сессии и её срок; "" — такой нет.
	Active(ctx context.Context, sessionID string) (id string, deadline time.Time, err error)
	// Create начинает попытку. Если незавершённая уже есть, новая не создаётся: возвращается id той, created = false.
	// Вопросы, выведенные из оборота после подбора, пропускаются, и максимум баллов считается без них; не осталось
	// ни одного — ErrNoQuestions.
	Create(ctx context.Context, sessionID string, a NewAttempt) (id string, created bool, err error)
	Attempt(ctx context.Context, sessionID, attemptID string) (Attempt, []TaskState, error)
	List(ctx context.Context, sessionID string) ([]ListItem, error)
	Task(ctx context.Context, sessionID, attemptID, taskID string) (Task, error)
	// SaveAnswer меняет ответ и отметку. ErrFinished, ErrExpired — попытка закончена или к моменту now срок вышел.
	SaveAnswer(ctx context.Context, sessionID, attemptID, taskID string, ans Answer, now time.Time) (TaskState, error)
	// Play засчитывает прослушивание и возвращает, сколько их стало; больше maxPlays — ErrListenLimit.
	// ErrNotFound — и для задания без аудирования.
	Play(ctx context.Context, sessionID, attemptID, taskID string, maxPlays int, now time.Time) (int, error)
	// Close завершает попытку: если срок вышел — Expired со временем завершения, равным сроку, иначе при manual —
	// Finished. Проверка (grade), итог, счётчики ответов (quiz) и XP сохраняются атомарно. Уже завершённую не меняет.
	Close(ctx context.Context, sessionID, attemptID string, now time.Time, manual bool, grade Grade) error
	// Scores — баллы завершённой попытки; ErrNotFinished — попытка идёт.
	Scores(ctx context.Context, sessionID, attemptID string) (Scores, error)
	// Review — задания завершённой попытки по порядку; ErrNotFinished — попытка идёт. IsCorrect заполняет сервис.
	Review(ctx context.Context, sessionID, attemptID string) ([]ReviewItem, error)
}

// Service — сценарии пробного КТ.
type Service struct {
	store Store
	cfg   Config
	now   func() time.Time
}

// New создаёт сервис.
func New(store Store, cfg Config) *Service { return &Service{store: store, cfg: cfg, now: time.Now} }

// State — попытка с сеткой заданий и временем сервера в момент ответа. Partial — вариант неполный: вопросов хватило
// не на все задания формата.
type State struct {
	Attempt
	Tasks      []TaskState
	ServerTime time.Time
	Remaining  int
	Partial    bool
}

// TaskView — задание с правилами блока.
type TaskView struct {
	Task
	CalculatorAllowed   bool
	PlaysLeft, MaxPlays int
}

// BlockResult — баллы блока против порога. Max — за задания, которые были в варианте; Partial — их меньше, чем в
// формате, и тогда Threshold уменьшен пропорционально (Config.thresholds).
type BlockResult struct {
	ID, Title             string
	Score, Max, Threshold int
	Passed, Partial       bool
}

// Result — итог попытки. Partial — неполон хотя бы один блок.
type Result struct {
	Scores
	PassPoints int
	Blocks     []BlockResult
	Partial    bool
}

// Seconds — сколько шла попытка.
func (r Result) Seconds() int { return int(r.FinishedAt.Sub(r.StartedAt) / time.Second) }

// Config — формат КТ в том виде, как он лежит в content/exam_config.json.
func (s *Service) Config() json.RawMessage { return s.cfg.raw }

// settle завершает попытку сессии, если её время вышло. С него начинается каждый запрос: отдельного фонового таймера
// нет, поэтому попытку, которую больше не открывали, закроет следующее обращение. Возвращает идущую попытку (только ID, Status и DeadlineAt); ID "" — такой нет.
func (s *Service) settle(ctx context.Context, sessionID string, now time.Time) (Attempt, error) {
	id, deadline, err := s.store.Active(ctx, sessionID)
	if err != nil || id == "" {
		return Attempt{}, err
	}
	if !now.Before(deadline) {
		return Attempt{}, s.store.Close(ctx, sessionID, id, now, false, s.grade)
	}
	return Attempt{ID: id, Status: Active, DeadlineAt: deadline}, nil
}

// Start начинает попытку; если есть незавершённая — *ActiveError.
func (s *Service) Start(ctx context.Context, sessionID, track string) (State, error) {
	t, ok := s.cfg.Tracks[track]
	if !ok {
		return State{}, &quiz.InvalidError{Message: "Нет такого направления"}
	}
	active, err := s.settle(ctx, sessionID, s.now())
	if err != nil {
		return State{}, err
	}
	if active.ID != "" {
		return State{}, &ActiveError{AttemptID: active.ID}
	}
	cands, err := s.store.Candidates(ctx, sessionID, t.Blocks)
	if err != nil {
		return State{}, err
	}
	ids, maxPoints := s.cfg.variant(t, cands)
	if len(ids) == 0 {
		return State{}, ErrNoQuestions
	}
	now := s.now().UTC().Truncate(time.Microsecond) // точность timestamptz
	id, created, err := s.store.Create(ctx, sessionID, NewAttempt{Track: track, QuestionIDs: ids, StartedAt: now,
		DeadlineAt: now.Add(time.Duration(t.Minutes) * time.Minute), MaxPoints: maxPoints, BlockPoints: s.cfg.blockPoints(t)})
	if err != nil {
		return State{}, err
	}
	if !created { // попытку начали одновременно в соседней вкладке
		return State{}, &ActiveError{AttemptID: id}
	}
	return s.state(ctx, sessionID, id)
}

// Get — попытка для продолжения после перезагрузки.
func (s *Service) Get(ctx context.Context, sessionID, attemptID string) (State, error) {
	if _, err := s.settle(ctx, sessionID, s.now()); err != nil {
		return State{}, err
	}
	return s.state(ctx, sessionID, attemptID)
}

func (s *Service) state(ctx context.Context, sessionID, attemptID string) (State, error) {
	a, tasks, err := s.store.Attempt(ctx, sessionID, attemptID)
	now := s.now()
	return State{Attempt: a, Tasks: tasks, ServerTime: now, Remaining: a.Remaining(now),
		Partial: s.partial(a.Track, len(tasks))}, err
}

// partial — в варианте направления меньше заданий, чем в формате. Больше нормы в блок не попадает, поэтому это то же,
// что неполный блок.
func (s *Service) partial(track string, tasks int) bool { return tasks < s.cfg.Tracks[track].Tasks }

// List — история попыток от новых к старым и время сервера, от которого считать остаток идущей.
func (s *Service) List(ctx context.Context, sessionID string) ([]ListItem, time.Time, error) {
	now := s.now()
	if _, err := s.settle(ctx, sessionID, now); err != nil {
		return nil, now, err
	}
	items, err := s.store.List(ctx, sessionID)
	for i := range items {
		items[i].Partial = s.partial(items[i].Track, items[i].Tasks)
	}
	return items, now, err
}

// Task — задание с выбранным ответом. Калькулятор разрешён везде, кроме иностранного языка.
func (s *Service) Task(ctx context.Context, sessionID, attemptID, taskID string) (TaskView, error) {
	if _, err := s.settle(ctx, sessionID, s.now()); err != nil {
		return TaskView{}, err
	}
	t, err := s.store.Task(ctx, sessionID, attemptID, taskID)
	limit := s.cfg.Rules.ListenMaxPlays
	return TaskView{Task: t, CalculatorAllowed: s.cfg.Rules.Calculator && t.Block != "english",
		PlaysLeft: max(0, limit-t.Plays), MaxPlays: limit}, err
}

// Answer сохраняет ответ и отметку «вернуться»; возвращает задание в сетке и оставшиеся секунды.
func (s *Service) Answer(ctx context.Context, sessionID, attemptID, taskID string, ans Answer) (TaskState, int, error) {
	if ans.Selected == nil && ans.Flagged == nil {
		return TaskState{}, 0, &quiz.InvalidError{Message: "Нужно поле selected или flagged"}
	}
	now := s.now()
	active, err := s.settle(ctx, sessionID, now)
	if err != nil {
		return TaskState{}, 0, err
	}
	if ans.Selected != nil {
		t, err := s.store.Task(ctx, sessionID, attemptID, taskID)
		if err != nil {
			return TaskState{}, 0, err
		}
		target := quiz.AnswerTarget{Kind: t.Question.Kind}
		for _, o := range t.Question.Options {
			target.OptionIDs = append(target.OptionIDs, o.ID)
		}
		if err := quiz.CheckSelected(target, *ans.Selected); err != nil {
			return TaskState{}, 0, err
		}
	}
	state, err := s.store.SaveAnswer(ctx, sessionID, attemptID, taskID, ans, now)
	return state, active.Remaining(now), err
}

// Listen засчитывает прослушивание и возвращает, сколько осталось.
func (s *Service) Listen(ctx context.Context, sessionID, attemptID, taskID string) (int, error) {
	now := s.now()
	if _, err := s.settle(ctx, sessionID, now); err != nil {
		return 0, err
	}
	plays, err := s.store.Play(ctx, sessionID, attemptID, taskID, s.cfg.Rules.ListenMaxPlays, now)
	if err != nil {
		return 0, err
	}
	return s.cfg.Rules.ListenMaxPlays - plays, nil
}

// Finish завершает попытку досрочно и возвращает итог; для завершённой или истёкшей — её итог.
func (s *Service) Finish(ctx context.Context, sessionID, attemptID string) (Result, error) {
	if err := s.store.Close(ctx, sessionID, attemptID, s.now().UTC().Truncate(time.Microsecond), true, s.grade); err != nil {
		return Result{}, err
	}
	return s.result(ctx, sessionID, attemptID)
}

// Result — итог завершённой попытки.
func (s *Service) Result(ctx context.Context, sessionID, attemptID string) (Result, error) {
	if _, err := s.settle(ctx, sessionID, s.now()); err != nil {
		return Result{}, err
	}
	return s.result(ctx, sessionID, attemptID)
}

func (s *Service) result(ctx context.Context, sessionID, attemptID string) (Result, error) {
	sc, err := s.store.Scores(ctx, sessionID, attemptID)
	if err != nil {
		return Result{}, err
	}
	t := s.cfg.Tracks[sc.Track]
	thresholds, pass := s.cfg.thresholds(t, sc.Tasks)
	res := Result{Scores: sc, PassPoints: pass}
	for _, id := range t.Blocks {
		b, score, tasks := s.cfg.Blocks[id], sc.ByBlock[id], sc.Tasks[id]
		res.Partial = res.Partial || tasks < b.Tasks
		res.Blocks = append(res.Blocks, BlockResult{ID: id, Title: b.Title, Score: score, Max: tasks * b.PointsPerTask,
			Threshold: thresholds[id], Passed: score >= thresholds[id], Partial: tasks < b.Tasks})
	}
	return res, nil
}

// Review — разбор завершённой попытки; block "" — все блоки, onlyMistakes — задания, за которые балл не полный.
func (s *Service) Review(ctx context.Context, sessionID, attemptID, block string, onlyMistakes bool) ([]ReviewItem, error) {
	if _, ok := s.cfg.Blocks[block]; !ok && block != "" {
		return nil, &quiz.InvalidError{Message: "Нет такого блока"}
	}
	if _, err := s.settle(ctx, sessionID, s.now()); err != nil {
		return nil, err
	}
	items, err := s.store.Review(ctx, sessionID, attemptID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].IsCorrect = items[i].Points == s.cfg.Blocks[items[i].Block].PointsPerTask
	}
	return slices.DeleteFunc(items, func(it ReviewItem) bool {
		return block != "" && it.Block != block || onlyMistakes && it.IsCorrect
	}), nil
}

// grade считает баллы. КТ сдан, если сумма не ниже проходного балла направления и каждый блок не ниже своего порога;
// у неполного варианта пороги пропорциональны (Config.thresholds), так же, как в result.
func (s *Service) grade(track string, tasks []Answered) Outcome {
	out := Outcome{Points: make([]int, len(tasks)), Full: make([]bool, len(tasks))}
	byBlock, count := map[string]int{}, map[string]int{}
	for i, a := range tasks {
		b := s.cfg.Blocks[a.Block]
		count[a.Block]++
		out.Points[i] = b.Points(a.Selected, a.Correct)
		out.Full[i] = out.Points[i] == b.PointsPerTask
		out.Total += out.Points[i]
		byBlock[a.Block] += out.Points[i]
	}
	thresholds, pass := s.cfg.thresholds(s.cfg.Tracks[track], count)
	out.Passed = out.Total >= pass
	for id, need := range thresholds {
		out.Passed = out.Passed && byBlock[id] >= need
	}
	return out
}

package kt

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
)

// Block — блок КТ (один предмет).
type Block struct {
	Title         string `json:"title"`
	Subject       string `json:"subject"`
	Tasks         int    `json:"tasks"`
	PointsPerTask int    `json:"points_per_task"`
	Threshold     int    `json:"threshold"`
	Answers       string `json:"answers"`
	Scoring       string `json:"scoring"`
}

// Track — направление КТ: какие блоки, сколько времени и проходной балл.
type Track struct {
	Title     string   `json:"title"`
	Minutes   int      `json:"minutes"`
	Tasks     int      `json:"tasks"`
	MaxPoints int      `json:"max_points"`
	Pass      int      `json:"pass"`
	Blocks    []string `json:"blocks"`
}

// Rules — правила экзамена.
type Rules struct {
	ListenMaxPlays int  `json:"listen_max_plays"`
	Calculator     bool `json:"calculator"`
}

// Config — формат КТ из content/exam_config.json.
type Config struct {
	Blocks map[string]Block `json:"blocks"`
	Tracks map[string]Track `json:"tracks"`
	Rules  Rules            `json:"rules"`

	raw json.RawMessage
}

// ParseConfig разбирает формат КТ и проверяет, что числа в нём сходятся: ошибка в конфиге должна остановить запуск
// сервера, а не исказить баллы.
func ParseConfig(data []byte) (Config, error) {
	cfg := Config{raw: data}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("формат КТ: %w", err)
	}
	for id, b := range cfg.Blocks {
		switch {
		case !slices.Contains(content.Subjects, id) || b.Subject != id: // блок и есть предмет: kt_tasks.block
			return Config{}, fmt.Errorf("формат КТ: блок %s, предмет %q", id, b.Subject)
		case b.Answers != answersSingle && b.Answers != answersAny:
			return Config{}, fmt.Errorf("формат КТ: блок %s, answers %q", id, b.Answers)
		case b.Scoring != scoringExact && b.Scoring != scoringPartial:
			return Config{}, fmt.Errorf("формат КТ: блок %s, scoring %q", id, b.Scoring)
		case b.Scoring == scoringPartial && b.PointsPerTask < 2: // иначе ответ с ошибкой получил бы полный балл
			return Config{}, fmt.Errorf("формат КТ: блок %s, points_per_task %d, а для %s нужно не меньше 2", id, b.PointsPerTask, scoringPartial)
		}
	}
	for _, id := range []string{"research", "profile"} { // Track в контракте
		t, ok := cfg.Tracks[id]
		if !ok || t.Minutes <= 0 {
			return Config{}, fmt.Errorf("формат КТ: направления %s нет или у него нет времени", id)
		}
		tasks, points := 0, 0
		for _, block := range t.Blocks {
			b, ok := cfg.Blocks[block]
			if !ok {
				return Config{}, fmt.Errorf("формат КТ: направление %s, нет блока %s", id, block)
			}
			tasks += b.Tasks
			points += b.Tasks * b.PointsPerTask
		}
		if tasks != t.Tasks || points != t.MaxPoints || t.Pass > points {
			return Config{}, fmt.Errorf("формат КТ: направление %s, по блокам %d заданий и %d баллов", id, tasks, points)
		}
	}
	return cfg, nil
}

// Значения answers и scoring.
const (
	answersSingle  = "single"          // только вопросы с одним ответом
	answersAny     = "single_or_multi" // один или несколько
	scoringExact   = "exact"           // балл, если выбраны ровно верные варианты
	scoringPartial = "multi_partial"   // одна ошибка (пропущен верный или выбран лишний) — 1 балл
)

// Points — баллы за задание блока. Без ответа — 0: пустой ответ не считается «пропущен один верный».
func (b Block) Points(selected, correct []string) int {
	if len(selected) == 0 {
		return 0
	}
	if quiz.Correct(selected, correct) {
		return b.PointsPerTask
	}
	if b.Scoring != scoringPartial {
		return 0
	}
	right := 0
	for _, id := range selected {
		if slices.Contains(correct, id) {
			right++
		}
	}
	if mistakes := (len(correct) - right) + (len(selected) - right); mistakes == 1 {
		return 1
	}
	return 0
}

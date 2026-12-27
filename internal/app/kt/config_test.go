package kt_test

import (
	"encoding/json"
	"strings"
	"testing"

	examfile "github.com/DarkIL1ght/M094Diploma/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
)

func config(t *testing.T) kt.Config {
	t.Helper()
	cfg, err := kt.ParseConfig(examfile.ExamConfig)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// Числа из docs/kt-m094.md: если формат в конфиге поменяли, справку нужно обновить вместе с ним.
func TestRealConfig(t *testing.T) {
	cfg := config(t)
	r, p := cfg.Tracks["research"], cfg.Tracks["profile"]
	if r.Tasks != 130 || r.MaxPoints != 150 || r.Minutes != 235 || r.Pass != 75 || len(r.Blocks) != 4 {
		t.Errorf("research: %+v", r)
	}
	if p.Tasks != 50 || p.MaxPoints != 70 || p.Minutes != 100 || p.Pass != 30 || len(p.Blocks) != 2 {
		t.Errorf("profile: %+v", p)
	}
	if cfg.Rules.ListenMaxPlays != 2 || !cfg.Rules.Calculator {
		t.Errorf("правила: %+v", cfg.Rules)
	}
}

func TestParseConfigRejectsInconsistent(t *testing.T) {
	src := string(examfile.ExamConfig)
	for name, r := range map[string][2]string{
		"не JSON":               {`"updated"`, `updated`},
		"заданий не столько":    {`"tasks": 130`, `"tasks": 131`},
		"баллов не столько":     {`"max_points": 70`, `"max_points": 71`},
		"неизвестный блок":      {`"blocks": ["algorithms", "databases"]`, `"blocks": ["algorithms", "physics"]`},
		"неизвестный подсчёт":   {`"scoring": "multi_partial"`, `"scoring": "half"`},
		"неизвестный вид":       {`"answers": "single_or_multi"`, `"answers": "any"`},
		"блок другого предмета": {`"subject": "tgo"`, `"subject": "english"`},
		"нет времени":           {`"minutes": 100`, `"minutes": 0`},
		"нет направления":       {`"profile": {`, `"other": {`},
		"порог выше максимума":  {`"pass": 75`, `"pass": 151`},
	} {
		bad := strings.Replace(src, r[0], r[1], 1)
		if bad == src {
			t.Fatalf("%s: в конфиге нет %s", name, r[0])
		}
		if _, err := kt.ParseConfig([]byte(bad)); err == nil {
			t.Errorf("%s: ошибки нет", name)
		}
	}
}

// С одним баллом за задание частичный ответ стоил бы столько же, сколько верный.
func TestParseConfigPartialNeedsTwoPoints(t *testing.T) {
	if b := config(t).Blocks["databases"]; b.Scoring != "multi_partial" || b.PointsPerTask != 2 {
		t.Fatalf("2 балла: %+v", b)
	}
	bad := strings.Replace(string(examfile.ExamConfig), `"points_per_task": 2`, `"points_per_task": 1`, 1)
	if _, err := kt.ParseConfig([]byte(bad)); err == nil || !strings.Contains(err.Error(), "points_per_task 1") {
		t.Fatalf("1 балл: %v", err)
	}
}

func TestPoints(t *testing.T) {
	cfg := config(t)
	alg, db := cfg.Blocks["algorithms"], cfg.Blocks["databases"]
	ab := []string{"a", "b"}
	for _, c := range []struct {
		name              string
		block             kt.Block
		selected, correct []string
		want              int
	}{
		{"один ответ, верно", alg, []string{"a"}, []string{"a"}, 1},
		{"один ответ, неверно", alg, []string{"b"}, []string{"a"}, 0},
		{"один ответ, пусто", alg, nil, []string{"a"}, 0},
		{"БД: все верные", db, []string{"b", "a"}, ab, 2},
		{"БД: пропущен один", db, []string{"a"}, ab, 1},
		{"БД: один лишний", db, []string{"a", "b", "c"}, ab, 1},
		{"БД: пропущен и лишний", db, []string{"a", "c"}, ab, 0},
		{"БД: два лишних", db, []string{"a", "b", "c", "d"}, ab, 0},
		{"БД: пропущены два", db, []string{"a"}, []string{"a", "b", "c"}, 0},
		{"БД: один верный, верно", db, []string{"a"}, []string{"a"}, 2},
		{"БД: один верный, неверно", db, []string{"b"}, []string{"a"}, 0},
		{"БД: без ответа — 0, а не «пропущен один»", db, nil, []string{"a"}, 0},
	} {
		if got := c.block.Points(c.selected, c.correct); got != c.want {
			t.Errorf("%s: %d, ожидалось %d", c.name, got, c.want)
		}
	}
}

// Конфиг отдаётся клиенту целиком, вместе с полями, которые сервер не использует.
func TestConfigKeepsSource(t *testing.T) {
	var got, want map[string]any
	if json.Unmarshal(kt.New(nil, config(t)).Config(), &got) != nil || json.Unmarshal(examfile.ExamConfig, &want) != nil {
		t.Fatal("не JSON")
	}
	if len(got) != len(want) || got["group"] != "M094" || got["scoring_rules"] == nil {
		t.Fatalf("поля: %v", got)
	}
}

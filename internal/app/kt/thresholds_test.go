package kt

import (
	"maps"
	"os"
	"testing"
)

func TestScaled(t *testing.T) {
	for _, c := range []struct{ threshold, got, full, want int }{
		{7, 30, 30, 7},  // полный вариант — порог прежний
		{7, 31, 30, 7},  // больше нормы не бывает, но и тогда не растёт
		{7, 15, 30, 4},  // 3.5 — вверх
		{7, 4, 30, 1},   // 0.93 — вверх, не 0
		{25, 10, 50, 5}, // делится нацело
		{7, 0, 30, 0},   // блок без заданий
		{7, 0, 0, 7},    // защита от деления на ноль
	} {
		if got := scaled(c.threshold, c.got, c.full); got != c.want {
			t.Errorf("scaled(%d, %d, %d) = %d, нужно %d", c.threshold, c.got, c.full, got, c.want)
		}
	}
}

func TestThresholds(t *testing.T) {
	data, err := os.ReadFile("../../../content/exam_config.json")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := ParseConfig(data)
	if err != nil {
		t.Fatal(err)
	}
	full := map[string]int{"algorithms": 30, "databases": 20}
	for _, c := range []struct {
		name   string
		tasks  map[string]int
		blocks map[string]int
		pass   int
	}{
		{"полный", full, map[string]int{"algorithms": 7, "databases": 7}, 30},
		// максимум 30 + 20 = 50 из 70: проходной ⌈30×50/70⌉ = 22, базы ⌈7×10/20⌉ = 4
		{"половина баз", map[string]int{"algorithms": 30, "databases": 10}, map[string]int{"algorithms": 7, "databases": 4}, 22},
		{"нет алгоритмов", map[string]int{"databases": 4}, map[string]int{"algorithms": 0, "databases": 2}, 4},
	} {
		blocks, pass := cfg.thresholds(cfg.Tracks["profile"], c.tasks)
		if !maps.Equal(blocks, c.blocks) || pass != c.pass {
			t.Errorf("%s: блоки %v, проходной %d", c.name, blocks, pass)
		}
		// порог достижим: не выше максимума блока
		for id, need := range blocks {
			if b := cfg.Blocks[id]; need > c.tasks[id]*b.PointsPerTask && c.tasks[id] < b.Tasks {
				t.Errorf("%s, %s: порог %d выше максимума", c.name, id, need)
			}
		}
	}
}

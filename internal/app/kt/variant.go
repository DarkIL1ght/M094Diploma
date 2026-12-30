package kt

import (
	"math/rand/v2"
	"slices"

	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
)

// variant собирает вариант: блоки в порядке направления, в каждом столько заданий, сколько в формате (вопросов
// меньше — все, что есть). В блоки с одним ответом вопросы «несколько ответов» не попадают. maxPoints — максимум баллов
// за выбранные задания.
func (c Config) variant(t Track, cands []quiz.Candidate) (ids []string, maxPoints int) {
	for _, id := range t.Blocks {
		b := c.Blocks[id]
		var pool []quiz.Candidate
		for _, q := range cands {
			if q.Subject == b.Subject && (b.Answers == answersAny || q.Kind == "single") {
				pool = append(pool, q)
			}
		}
		picked := pickBlock(pool, b.Tasks)
		ids = append(ids, picked...)
		maxPoints += len(picked) * b.PointsPerTask
	}
	return ids, maxPoints
}

// blockPoints — баллы за задание в блоках направления.
func (c Config) blockPoints(t Track) map[string]int {
	out := map[string]int{}
	for _, id := range t.Blocks {
		out[id] = c.Blocks[id].PointsPerTask
	}
	return out
}

// pickBlock берёт n заданий поровну из всех тем блока и ставит их по порядку тем.
func pickBlock(pool []quiz.Candidate, n int) []string {
	var topics []string
	byTopic := map[string][]quiz.Candidate{}
	for _, q := range pool {
		if _, ok := byTopic[q.TopicID]; !ok {
			topics = append(topics, q.TopicID)
		}
		byTopic[q.TopicID] = append(byTopic[q.TopicID], q)
	}
	// из каких тем взять на задание больше, когда n не делится поровну, — случайно
	turn := slices.Clone(topics)
	rand.Shuffle(len(turn), func(i, j int) { turn[i], turn[j] = turn[j], turn[i] })
	quota := map[string]int{}
	for left := min(n, len(pool)); left > 0; {
		for _, id := range turn {
			if left > 0 && quota[id] < len(byTopic[id]) {
				quota[id]++
				left--
			}
		}
	}
	var chosen []quiz.Candidate
	for _, id := range topics {
		chosen = append(chosen, pickTopic(byTopic[id], quota[id])...)
	}
	return quiz.Grouped(chosen) // один материал бывает и в соседних темах (таблицы в SQL)
}

// pickTopic берёт n вопросов темы: сначала те, на которые отвечали реже. Вместе с вопросом к тексту или таблице
// берутся остальные вопросы к ним же, чтобы не читать новый текст ради каждого задания.
func pickTopic(cands []quiz.Candidate, n int) []quiz.Candidate {
	quiz.FreshFirst(cands)
	var out []quiz.Candidate
	taken := map[string]bool{}
	for _, q := range cands {
		if taken[q.ID] {
			continue
		}
		for _, other := range cands {
			same := other.ID == q.ID || q.SharedID != "" && other.SharedID == q.SharedID
			if same && !taken[other.ID] && len(out) < n {
				taken[other.ID] = true
				out = append(out, other)
			}
		}
	}
	return out
}

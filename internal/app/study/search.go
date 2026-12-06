package study

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Поиск по разделам (Ctrl+K) — в памяти: разделов сотни, индекс в базе не нужен (docs/db.md).
//
// Слова запроса сравниваются со словами разделов без морфологического словаря:
//   - совпадение целиком;
//   - слово раздела начинается со слова запроса («сорт» → «сортировка») — запрос набирается по буквам;
//   - общее начало длиной не меньше max(4, длина запроса − 2) — это покрывает окончания
//     («сортировка» → «сортировки», «деревья» → «дерево»).
//
// Вес слова — IDF: чем в меньшем числе разделов оно встречается, тем оно важнее. Совпадение в названии
// раздела весит больше, чем в названии темы, а оно — больше, чем в тексте. Разделы, где нашлось больше
// разных слов запроса, идут выше.

// SearchResult — найденный раздел.
type SearchResult struct {
	SectionID, Title, TopicID, TopicTitle, Subject string
	Snippet                                        string
}

const (
	minTokenLen   = 2   // короче — не слово для поиска
	minPrefixLen  = 3   // с какой длины слово запроса ищется как начало слова
	minStemLen    = 4   // общее начало слов с разными окончаниями — не короче
	stemSlack     = 3   // сколько букв окончания у каждого из двух слов может не совпасть («-ого» против «-ый»)
	snippetRunes  = 160 // длина фрагмента текста в результате
	snippetBefore = 40  // сколько знаков показывать до найденного слова

	weightExact  = 1.0
	weightPrefix = 0.8
	weightStem   = 0.7

	boostTitle = 3.0
	boostTopic = 1.5
	bodySat    = 1.2 // насыщение частоты слова в тексте: десятое упоминание почти ничего не добавляет
)

type index struct {
	docs  []indexedDoc
	vocab map[string][]posting // слово → в каких разделах и полях встречается
}

type indexedDoc struct {
	Doc
	plain []rune // текст без разметки Markdown — для фрагмента
	lower []rune // он же в нижнем регистре, ё → е; позиции совпадают с plain
}

type posting struct {
	doc                int
	title, topic, body int // сколько раз слово встречается в поле
}

func newIndex(docs []Doc) *index {
	idx := &index{vocab: map[string][]posting{}}
	for i, d := range docs {
		plain := []rune(plainText(d.BodyMD))
		idx.docs = append(idx.docs, indexedDoc{Doc: d, plain: plain, lower: fold(plain)})
		counts := map[string]*posting{}
		add := func(text string, field func(*posting)) {
			for _, t := range tokens(text) {
				p, ok := counts[t]
				if !ok {
					p = &posting{doc: i}
					counts[t] = p
				}
				field(p)
			}
		}
		add(d.Title, func(p *posting) { p.title++ })
		add(d.TopicTitle, func(p *posting) { p.topic++ })
		add(d.BodyMD, func(p *posting) { p.body++ })
		for t, p := range counts {
			idx.vocab[t] = append(idx.vocab[t], *p)
		}
	}
	return idx
}

// hit — что нашлось в одном разделе по одному слову запроса.
type hit struct {
	title, topic, body float64
	token              string // самое весомое совпавшее слово — по нему ищется фрагмент
	tokenWeight        float64
}

func (h *hit) score() float64 {
	return boostTitle*h.title + boostTopic*h.topic + h.body/(h.body+bodySat)
}

func (idx *index) search(query string, limit int) []SearchResult {
	terms := tokens(query)
	slices.Sort(terms)
	terms = slices.Compact(terms)
	if len(terms) == 0 || len(idx.docs) == 0 || limit <= 0 {
		return []SearchResult{}
	}

	n := float64(len(idx.docs))
	score := make([]float64, len(idx.docs))
	matched := make([]int, len(idx.docs))      // сколько разных слов запроса нашлось
	snippetAt := make([]string, len(idx.docs)) // слово для фрагмента
	snippetW := make([]float64, len(idx.docs))
	for _, term := range terms {
		q := []rune(term)
		hits := map[int]*hit{}
		for tok, posts := range idx.vocab {
			w := match(q, []rune(tok))
			if w == 0 {
				continue
			}
			for _, p := range posts {
				h, ok := hits[p.doc]
				if !ok {
					h = &hit{}
					hits[p.doc] = h
				}
				h.title = max(h.title, w*min(float64(p.title), 1))
				h.topic = max(h.topic, w*min(float64(p.topic), 1))
				h.body += w * float64(p.body)
				if p.body > 0 && w > h.tokenWeight {
					h.token, h.tokenWeight = tok, w
				}
			}
		}
		df := float64(len(hits))
		idf := math.Log(1 + (n-df+0.5)/(df+0.5))
		for d, h := range hits {
			score[d] += idf * h.score()
			matched[d]++
			if h.token != "" && idf*h.tokenWeight > snippetW[d] {
				snippetAt[d], snippetW[d] = h.token, idf*h.tokenWeight
			}
		}
	}

	var found []int
	for d := range idx.docs {
		if matched[d] > 0 {
			found = append(found, d)
		}
	}
	// при равенстве — порядок разделов в учебнике (так их отдаёт хранилище)
	slices.SortStableFunc(found, func(a, b int) int {
		if matched[a] != matched[b] {
			return matched[b] - matched[a]
		}
		switch {
		case score[a] > score[b]:
			return -1
		case score[a] < score[b]:
			return 1
		}
		return 0
	})
	if len(found) > limit {
		found = found[:limit]
	}
	out := make([]SearchResult, len(found))
	for i, d := range found {
		doc := idx.docs[d]
		out[i] = SearchResult{
			SectionID: doc.SectionID, Title: doc.Title, TopicID: doc.TopicID, TopicTitle: doc.TopicTitle,
			Subject: doc.Subject, Snippet: doc.snippet(snippetAt[d]),
		}
	}
	return out
}

// match — вес совпадения слова запроса q со словом раздела t; 0 — не совпадает.
func match(q, t []rune) float64 {
	common := 0
	for common < len(q) && common < len(t) && q[common] == t[common] {
		common++
	}
	switch {
	case common == len(q) && common == len(t):
		return weightExact
	case common == len(q) && len(q) >= minPrefixLen:
		return weightPrefix
	case common >= minStemLen && len(q)-common <= stemSlack && len(t)-common <= stemSlack:
		return weightStem
	}
	return 0
}

// snippet — фрагмент текста вокруг первого вхождения слова; без слова — начало текста.
func (d indexedDoc) snippet(token string) string {
	start := 0
	if token != "" {
		if at := indexWord(d.lower, []rune(token)); at >= 0 {
			start = max(0, at-snippetBefore)
			// начинаем с начала слова, а не с середины
			for start > 0 && !unicode.IsSpace(d.plain[start-1]) {
				start--
			}
		}
	}
	end := min(len(d.plain), start+snippetRunes)
	if end < len(d.plain) {
		// обрезаем по концу слова
		for e := end; e > start+snippetRunes/2; e-- {
			if unicode.IsSpace(d.plain[e]) {
				end = e
				break
			}
		}
	}
	s := strings.TrimSpace(string(d.plain[start:end]))
	if start > 0 {
		s = "…" + s
	}
	if end < len(d.plain) {
		s += "…"
	}
	return s
}

// indexWord — позиция слова в тексте, где оно стоит с начала слова (не внутри другого).
func indexWord(text, word []rune) int {
	for i := 0; i+len(word) <= len(text); i++ {
		if i > 0 && isWordRune(text[i-1]) {
			continue
		}
		if slices.Equal(text[i:i+len(word)], word) {
			return i
		}
	}
	return -1
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// tokens — слова текста в нижнем регистре, ё → е; слова короче minTokenLen отбрасываются.
func tokens(s string) []string {
	words := strings.FieldsFunc(string(fold([]rune(s))), func(r rune) bool { return !isWordRune(r) })
	out := words[:0]
	for _, w := range words {
		if len([]rune(w)) >= minTokenLen {
			out = append(out, w)
		}
	}
	return out
}

// fold переводит в нижний регистр и заменяет ё на е, сохраняя число знаков: позиции в plain и lower совпадают.
func fold(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		r = unicode.ToLower(r)
		if r == 'ё' {
			r = 'е'
		}
		out[i] = r
	}
	return out
}

var (
	mdImage    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLink     = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdEmphasis = regexp.MustCompile("[*`~]+|__") // одиночное _ остаётся: оно бывает в именах (sum_hash)
	mdLineMark = regexp.MustCompile(`^\s*(#{1,6}\s+|>\s*|[-*+]\s+|\d+[.)]\s+)`)
	mdTableSep = regexp.MustCompile(`^\s*\|?\s*:?-{3,}`)
	spaces     = regexp.MustCompile(`\s+`)
)

// plainText убирает из Markdown разметку для фрагмента в результатах поиска. Блоки кода выбрасываются:
// в одной строке фрагмента они нечитаемы (искать по ним при этом можно — индекс строится по исходному тексту).
func plainText(md string) string {
	var b strings.Builder
	inCode := false
	for line := range strings.SplitSeq(md, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
			continue
		}
		if inCode || mdTableSep.MatchString(line) {
			continue
		}
		line = mdLineMark.ReplaceAllString(line, "")
		line = mdImage.ReplaceAllString(line, "$1")
		line = mdLink.ReplaceAllString(line, "$1")
		line = mdEmphasis.ReplaceAllString(line, "")
		line = strings.ReplaceAll(line, "|", " ")
		b.WriteString(line)
		b.WriteByte(' ')
	}
	return strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
}

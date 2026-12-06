package study

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var docs = []Doc{
	{SectionID: "s-bubble", Title: "Сортировка пузырьком", TopicID: "t-sort", TopicTitle: "Сортировки", Subject: "algorithms",
		BodyMD: "Соседние элементы массива сравниваются и меняются местами. Сложность — O(n²)."},
	{SectionID: "s-quick", Title: "Быстрая сортировка", TopicID: "t-sort", TopicTitle: "Сортировки", Subject: "algorithms",
		BodyMD: "Алгоритм выбирает **опорный элемент** и разделяет массив на две части.\n\n```python\ndef quicksort(xs):\n    return xs\n```\n\nСредняя сложность — O(n log n)."},
	{SectionID: "s-bfs", Title: "Обход в ширину", TopicID: "t-graph", TopicTitle: "Графы", Subject: "algorithms",
		BodyMD: "Вершины графа обходятся по слоям с помощью очереди. Деревья — частный случай графов."},
	{SectionID: "s-select", Title: "SELECT", TopicID: "t-sql", TopicTitle: "Запросы SQL", Subject: "databases",
		BodyMD: "Оператор SELECT выбирает строки из таблицы. Ключевое слово WHERE задаёт условие; sum_hash — пример имени."},
	{SectionID: "s-binary", Title: "Бинарный поиск", TopicID: "t-search", TopicTitle: "Поиск", Subject: "algorithms",
		BodyMD: "Делит отсортированный диапазон пополам."},
}

func ids(rs []SearchResult) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.SectionID
	}
	return out
}

func TestSearchMatchesWordForms(t *testing.T) {
	idx := newIndex(docs)
	cases := map[string][]string{
		"сортировка":     {"s-quick", "s-bubble"}, // «сортировки» в теме, «сортировка» в названии
		"сорт":           {"s-quick", "s-bubble"}, // начало слова, пока пользователь печатает
		"дерево":         {"s-bfs"},               // «деревья»
		"графы":          {"s-bfs"},
		"select":         {"s-select"},
		"Ключевое":       {"s-select"}, // регистр
		"ключевои":       {"s-select"}, // опечатка в окончании
		"елочка":         {},
		"ёлки":           {},
		"quicksort":      {"s-quick"}, // код тоже ищется
		"   ":            {},
		"о":              {}, // слишком короткое слово
		"массив опорный": {"s-quick", "s-bubble"},
		// запрос длиннее слова раздела: «-ого» против «-ый», у обоих слов не совпадает окончание
		"бинарного поиска": {"s-binary"},
		"бинарного":        {"s-binary"},
	}
	for q, want := range cases {
		got := ids(idx.search(q, 10))
		slices.Sort(want)
		gotSorted := slices.Clone(got)
		slices.Sort(gotSorted)
		if !slices.Equal(gotSorted, want) {
			t.Errorf("%q: найдено %v, ожидалось %v", q, got, want)
		}
	}
}

func TestSearchRanking(t *testing.T) {
	idx := newIndex(docs)
	// оба слова есть только в быстрой сортировке; «массив» есть и в пузырьке
	if got := ids(idx.search("массив опорный", 10)); got[0] != "s-quick" {
		t.Fatalf("раздел с обоими словами — первым: %v", got)
	}
	// совпадение в названии раздела весит больше, чем в тексте
	if got := ids(idx.search("пузырьком", 10)); got[0] != "s-bubble" {
		t.Fatalf("%v", got)
	}
	// редкое слово («очереди», один раздел) важнее частого («элемент», два раздела)
	if got := ids(idx.search("элемент очереди", 10)); got[0] != "s-bfs" {
		t.Fatalf("IDF: %v", got)
	}
	if got := idx.search("сортировка", 1); len(got) != 1 {
		t.Fatalf("limit: %d результатов", len(got))
	}
	if got := idx.search("сортировка", 0); len(got) != 0 {
		t.Fatal("limit 0")
	}
	if got := newIndex(nil).search("сортировка", 5); got == nil || len(got) != 0 {
		t.Fatal("пустой индекс — пустой список, а не nil")
	}
}

func TestSearchResultFields(t *testing.T) {
	r := newIndex(docs).search("очередь", 5)
	if len(r) != 1 {
		t.Fatalf("%v", r)
	}
	want := SearchResult{SectionID: "s-bfs", Title: "Обход в ширину", TopicID: "t-graph", TopicTitle: "Графы", Subject: "algorithms",
		Snippet: r[0].Snippet}
	if r[0] != want || !strings.Contains(r[0].Snippet, "очереди") {
		t.Fatalf("%+v", r[0])
	}
}

func TestSnippet(t *testing.T) {
	long := strings.Repeat("вводный текст ", 30) + "здесь **опорный** элемент " + strings.Repeat("и дальше текст ", 30)
	idx := newIndex([]Doc{{SectionID: "s", Title: "T", BodyMD: long}})
	s := idx.search("опорный", 1)[0].Snippet
	if !strings.HasPrefix(s, "…") || !strings.HasSuffix(s, "…") || !strings.Contains(s, "здесь опорный элемент") {
		t.Fatalf("фрагмент вокруг слова, без разметки: %q", s)
	}
	if n := len([]rune(s)); n > snippetRunes+2 {
		t.Fatalf("фрагмент длиной %d", n)
	}
	if strings.HasPrefix(strings.TrimPrefix(s, "…"), "екст") || strings.HasPrefix(strings.TrimPrefix(s, "…"), "кст") {
		t.Fatalf("фрагмент начинается с середины слова: %q", s)
	}

	// слово только в названии и в коде — фрагмент с начала текста, без кода
	s = newIndex(docs).search("quicksort", 1)[0].Snippet
	if !strings.HasPrefix(s, "Алгоритм выбирает опорный элемент") || strings.Contains(s, "def") {
		t.Fatalf("%q", s)
	}
	short := newIndex([]Doc{{SectionID: "s", Title: "Граф", BodyMD: "Коротко."}}).search("граф", 1)[0].Snippet
	if short != "Коротко." {
		t.Fatalf("короткий текст без многоточий: %q", short)
	}
}

func TestPlainText(t *testing.T) {
	md := "# Заголовок\n\n> цитата\n\n- пункт *курсив* и `код`\n1. первый\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n" +
		"[ссылка](https://example.com) ![рисунок](x.png) ~~старое~~ __жирное__ sum_hash\n\n```sql\nselect 1;\n```"
	want := "Заголовок цитата пункт курсив и код первый a b 1 2 ссылка рисунок старое жирное sum_hash"
	if got := plainText(md); got != want {
		t.Fatalf("\n%q\n%q", got, want)
	}
}

func TestMatch(t *testing.T) {
	cases := []struct {
		q, tok string
		want   float64
	}{
		{"граф", "граф", weightExact},
		{"граф", "графы", weightPrefix},
		{"гр", "графы", 0}, // два знака — только целое слово
		{"гр", "гр", weightExact},
		{"графы", "граф", weightStem},
		{"сортировка", "сортировкой", weightStem},
		{"сортировка", "сорт", 0},
		{"дерево", "деревья", weightStem},
		{"кот", "код", 0},
	}
	for _, c := range cases {
		if got := match([]rune(c.q), []rune(c.tok)); got != c.want {
			t.Errorf("%q ~ %q: %v, ожидалось %v", c.q, c.tok, got, c.want)
		}
	}
}

// docStore — хранилище только для поиска: считает обращения и меняет версию контента.
type docStore struct {
	Store
	docs             []Doc
	version          string
	verErr, docsErr  error
	verCalls, builds int
}

func (s *docStore) ContentVersion(context.Context) (string, error) {
	s.verCalls++
	return s.version, s.verErr
}

func (s *docStore) SearchDocs(context.Context) ([]Doc, error) {
	s.builds++
	return s.docs, s.docsErr
}

func TestSearchIndexRefresh(t *testing.T) {
	st := &docStore{docs: docs[:1], version: "v1"}
	svc := New(st, nil)
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	search := func(q string) []string {
		t.Helper()
		r, err := svc.Search(context.Background(), q, 5)
		if err != nil {
			t.Fatal(err)
		}
		return ids(r)
	}

	if got := search("пузырьком"); len(got) != 1 || st.builds != 1 {
		t.Fatalf("индекс строится при первом поиске: %v, построений %d", got, st.builds)
	}
	search("пузырьком")
	if st.verCalls != 1 {
		t.Fatalf("в пределах минуты версия не проверяется: %d", st.verCalls)
	}

	// контент перезагрузили: через минуту индекс перестраивается
	st.docs, st.version = docs, "v2"
	if got := search("очереди"); len(got) != 0 {
		t.Fatalf("до проверки версии — старый индекс: %v", got)
	}
	now = now.Add(refreshEvery)
	if got := search("очереди"); len(got) != 1 || st.builds != 2 {
		t.Fatalf("после смены версии: %v, построений %d", got, st.builds)
	}

	// версия та же — не перестраивается
	now = now.Add(refreshEvery)
	search("очереди")
	if st.builds != 2 || st.verCalls != 3 {
		t.Fatalf("построений %d, проверок %d", st.builds, st.verCalls)
	}

	// база недоступна — ищем по тому, что есть, и не ходим в базу при каждом поиске
	st.verErr = errors.New("нет базы")
	now = now.Add(refreshEvery)
	if got := search("очереди"); len(got) != 1 {
		t.Fatalf("старый индекс при ошибке: %v", got)
	}
	calls := st.verCalls
	for range 3 {
		search("очереди")
	}
	if st.verCalls != calls {
		t.Fatalf("пока база лежит, следующая проверка — не раньше чем через минуту: проверок %d, было %d", st.verCalls, calls)
	}
	st.verErr, st.docsErr, st.version = nil, errors.New("нет базы"), "v3"
	now = now.Add(refreshEvery)
	if got := search("очереди"); len(got) != 1 {
		t.Fatalf("старый индекс при ошибке чтения: %v", got)
	}
	builds := st.builds
	search("очереди")
	if st.builds != builds {
		t.Fatal("после ошибки чтения следующая попытка — тоже не раньше чем через минуту")
	}
	// база вернулась — индекс перестраивается
	st.docsErr = nil
	now = now.Add(refreshEvery)
	search("очереди")
	if st.builds != builds+1 {
		t.Fatalf("после восстановления базы индекс перестраивается: построений %d", st.builds)
	}
}

func TestSearchFailsWithoutIndex(t *testing.T) {
	for _, st := range []*docStore{
		{verErr: errors.New("нет базы")},
		{docsErr: errors.New("нет базы")},
	} {
		svc := New(st, nil)
		if _, err := svc.Search(context.Background(), "граф", 5); err == nil {
			t.Fatal("без индекса ошибка хранилища должна вернуться")
		}
		// индекса нет — искать не по чему, поэтому следующий поиск снова спрашивает базу
		st.verErr, st.docsErr, st.docs = nil, nil, docs
		if r, err := svc.Search(context.Background(), "очереди", 5); err != nil || len(r) != 1 {
			t.Fatalf("база вернулась — индекс строится сразу: %v, %v", r, err)
		}
	}
}

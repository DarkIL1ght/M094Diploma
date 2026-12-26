package kt_test

import (
	"os"
	"slices"
	"testing"

	"github.com/DarkIL1ght/M094Diploma/internal/app/content"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt"
	"github.com/DarkIL1ght/M094Diploma/internal/app/kt/kttest"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz"
	"github.com/DarkIL1ght/M094Diploma/internal/app/quiz/quiztest"
)

// На вопросах из content/seed оба направления собираются полностью и за верные ответы дают максимум баллов.
func TestRealSeedGivesFullVariants(t *testing.T) {
	seed, err := content.Read(os.DirFS("../../../content/seed"))
	if err != nil {
		t.Fatal(err)
	}
	position := map[string]int{}
	for _, topic := range seed.Topics {
		position[topic.ExtID] = topic.Position
	}
	var qs []quiztest.Question
	correct := map[string][]string{}
	for _, q := range seed.Questions {
		out := quiztest.Question{Question: quiz.Question{ID: q.ExtID, Subject: q.Subject, TopicID: q.Topic, Kind: q.Kind,
			SharedID: q.SharedMaterial, ListenText: q.ListenText}}
		for _, o := range q.Options {
			out.Options = append(out.Options, quiz.Option{ID: o.ExtID})
			if o.IsCorrect {
				out.Correct = append(out.Correct, o.ExtID)
			}
		}
		qs, correct[q.ExtID] = append(qs, out), out.Correct
	}
	slices.SortStableFunc(qs, func(a, b quiztest.Question) int { return position[a.TopicID] - position[b.TopicID] })

	for track, want := range map[string][2]int{"research": {130, 150}, "profile": {50, 70}} {
		svc := kt.New(kttest.New(qs...), config(t))
		a := start(t, svc, track)
		if len(a.Tasks) != want[0] {
			t.Fatalf("%s: заданий %d", track, len(a.Tasks))
		}
		texts, listen := map[string]bool{}, 0
		for _, task := range a.Tasks {
			v, err := svc.Task(ctx, "me", a.ID, task.ID)
			if err != nil {
				t.Fatal(err)
			}
			if v.Question.ListenText != "" {
				listen++
			}
			if task.Block == "english" && v.Question.SharedID != "" {
				texts[v.Question.SharedID] = true
			}
			sel := correct[task.ID]
			if _, _, err := svc.Answer(ctx, "me", a.ID, task.ID, kt.Answer{Selected: &sel}); err != nil {
				t.Fatal(err)
			}
		}
		if track == "research" && (listen == 0 || len(texts) == 0 || len(texts) > 4) {
			t.Errorf("английский: аудирований %d, текстов для чтения %d", listen, len(texts))
		}
		if r, err := svc.Finish(ctx, "me", a.ID); err != nil || r.Total != want[1] || !r.Passed {
			t.Errorf("%s: %+v, %v", track, r, err)
		}
	}
}

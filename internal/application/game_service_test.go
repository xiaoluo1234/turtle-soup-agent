package application

import (
	"context"
	"testing"

	"turtle/internal/agent/intent"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
	"turtle/internal/infrastructure/persistence/memory"
)

type countingJudge struct {
	calls  int
	answer string
}

func (j *countingJudge) Evaluate(_ context.Context, _ puzzle.Puzzle, _ []game.QA, _ intent.Kind, _ string) (game.Decision, error) {
	j.calls++
	if j.answer != "" {
		return game.Decision{Answer: j.answer}, nil
	}
	return game.Decision{Answer: "YES"}, nil
}

func TestGameActionsAndReplay(t *testing.T) {
	j := &countingJudge{}
	svc := Service{Repo: memory.New(), Judge: j, Puzzle: puzzle.Puzzle{Title: "题", Surface: "面", Solution: "底", Pass: 80, Facts: []puzzle.Fact{{Text: "事实", Weight: 100}}}}
	firstQuestion := true
	for i, kind := range []intent.Kind{intent.Start, intent.Hint, intent.Ask, intent.Ask} {
		text := ""
		if kind == intent.Ask {
			text = "是吗"
		}
		m := Message{Kind: kind, Group: "A", ID: string(rune('a' + i)), User: "甲", Text: text}
		if r := svc.Handle(t.Context(), m); r.Err != nil || r.Reply == "" || r.Confirmed != (kind == intent.Ask && firstQuestion) {
			t.Fatal(r)
		}
		if kind == intent.Ask {
			firstQuestion = false
		}
		if r := svc.Handle(t.Context(), m); !r.Duplicate || r.Reply != "" {
			t.Fatal(r)
		}
	}
	for _, verdict := range []string{"NO", "UNKNOWN", "PARTIAL", "INVALID", "IRRELEVANT"} {
		j.answer = verdict
		r := svc.Handle(t.Context(), Message{Kind: intent.Ask, Group: "A", ID: verdict, User: "乙", Text: verdict})
		if r.Err != nil || r.Confirmed {
			t.Fatalf("unexpected result for %s: %+v", verdict, r)
		}
	}
	if j.calls != 6 {
		t.Fatal(j.calls)
	}
}

package application

import (
	"context"
	"testing"

	"turtle/internal/agent/intent"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
	"turtle/internal/infrastructure/persistence/memory"
)

type countingJudge struct{ calls int }

func (j *countingJudge) Evaluate(_ context.Context, _ puzzle.Puzzle, _ []game.QA, _ intent.Kind, _ string) (game.Decision, error) {
	j.calls++
	return game.Decision{Answer: "YES"}, nil
}

func TestLocalCommandsAndReplay(t *testing.T) {
	j := &countingJudge{}
	svc := Service{Repo: memory.New(), Judge: j, Puzzle: puzzle.Puzzle{Title: "题", Surface: "面", Solution: "底", Pass: 80, Facts: []puzzle.Fact{{Text: "事实", Weight: 100}}}}
	for i, text := range []string{"开局", "进度", "提示", "还原", "是吗", "是吗"} {
		m := Message{Group: "A", ID: string(rune('a' + i)), User: "甲", Text: text, Mentioned: true}
		if r := svc.Handle(t.Context(), m); r.Err != nil || r.Reply == "" {
			t.Fatal(r)
		}
		if r := svc.Handle(t.Context(), m); !r.Duplicate || r.Reply != "" {
			t.Fatal(r)
		}
	}
	if j.calls != 1 {
		t.Fatal(j.calls)
	}
}

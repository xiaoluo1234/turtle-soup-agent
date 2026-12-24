package application

import (
	"context"
	"time"
	"turtle/internal/telemetry"

	"turtle/internal/agent/intent"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
)

type Judge interface {
	Evaluate(context.Context, puzzle.Puzzle, []game.QA, intent.Kind, string) (game.Decision, error)
}

type Service struct {
	Repo   game.Repository
	Puzzle puzzle.Puzzle
	Judge  Judge
}

func (a Service) play(ctx context.Context, s *game.Session, m Message) (string, error) {
	kind, text := intent.Parse(m.Text)
	if kind == intent.Start {
		return s.Start(a.Puzzle, m.User)
	}
	if !s.Join(m.User) {
		return "请先发送「开始游戏」。", nil
	}
	switch kind {
	case intent.Hint:
		return s.RequestHint(), nil
	case intent.Progress:
		return s.Progress(), nil
	case intent.Solve:
		if text == "" {
			return "请在还原指令后写出推理。", nil
		}
	case intent.Ask:
		if answer, ok := s.Previous(text); ok {
			telemetry.Log(ctx).Info("复用已答问题")
			return answer, nil
		}
	}
	at := time.Now()
	telemetry.Log(ctx).Info("开始判题", "solve", kind == intent.Solve, "history", len(s.History))
	d, err := a.Judge.Evaluate(ctx, s.Puzzle, s.History, kind, text)
	telemetry.Stage(ctx, "模型判定", at, err, "grades", len(d.Grades), "discoveries", len(d.Discover))
	if err != nil {
		return "", err
	}
	if kind == intent.Solve {
		return s.SubmitSolution(d)
	}
	return s.RecordAnswer(m.User, text, d)
}

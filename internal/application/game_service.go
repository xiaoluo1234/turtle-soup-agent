package application

import (
	"context"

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
			return answer, nil
		}
	}
	d, err := a.Judge.Evaluate(ctx, s.Puzzle, s.History, kind, text)
	if err != nil {
		return "", err
	}
	if kind == intent.Solve {
		return s.SubmitSolution(d)
	}
	return s.RecordAnswer(m.User, text, d)
}

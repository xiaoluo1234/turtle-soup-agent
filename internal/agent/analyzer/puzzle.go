package analyzer

import (
	"context"
	"encoding/json"

	"turtle/internal/agent"
	"turtle/internal/agent/prompt"
	"turtle/internal/domain/puzzle"
)

func Analyze(ctx context.Context, m agent.Model, p puzzle.Puzzle) (puzzle.Puzzle, error) {
	var draft puzzle.Puzzle
	req, err := agent.NewRequest(prompt.Analysis, prompt.DraftSchema, p)
	if err != nil {
		return draft, err
	}
	raw, err := m.Generate(ctx, req)
	if err != nil {
		return draft, err
	}
	if json.Unmarshal(raw, &draft) != nil {
		return draft, puzzle.ErrInvalid
	}
	draft.Title = p.Title
	draft.Surface = p.Surface
	draft.Solution = p.Solution
	return draft, draft.Validate()
}

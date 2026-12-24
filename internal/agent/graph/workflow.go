package graph

import (
	"context"
	"encoding/json"

	"github.com/cloudwego/eino/compose"

	"turtle/internal/agent"
	"turtle/internal/agent/evaluator"
	"turtle/internal/agent/intent"
	"turtle/internal/agent/judge"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
)

type input struct {
	Puzzle  puzzle.Puzzle
	History []game.QA
	Kind    intent.Kind
	Text    string
}

type Workflow struct {
	run compose.Runnable[input, game.Decision]
}

func prepare(_ context.Context, in input) (agent.Request, error) {
	if in.Kind == intent.Solve {
		return evaluator.Solution(in.Puzzle, in.Text)
	}
	return judge.Question(in.Puzzle, in.Text, in.History)
}

func decode(_ context.Context, raw json.RawMessage) (game.Decision, error) {
	var d game.Decision
	if json.Unmarshal(raw, &d) != nil {
		return d, game.ErrInvalid
	}
	return d, nil
}

func New(ctx context.Context, model agent.Model) (*Workflow, error) {
	chain := compose.NewChain[input, game.Decision]()
	chain.AppendLambda(compose.InvokableLambda(prepare), compose.WithNodeName("prepare")).
		AppendLambda(compose.InvokableLambda(model.Generate), compose.WithNodeName("generate")).
		AppendLambda(compose.InvokableLambda(decode), compose.WithNodeName("decode"))
	run, err := chain.Compile(ctx)
	if err != nil {
		return nil, err
	}
	return &Workflow{run}, nil
}

func (w *Workflow) Evaluate(ctx context.Context, p puzzle.Puzzle, h []game.QA, k intent.Kind, text string) (game.Decision, error) {
	return w.run.Invoke(ctx, input{p, h, k, text})
}

package judge

import (
	"turtle/internal/agent"
	"turtle/internal/agent/memory"
	"turtle/internal/agent/prompt"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
)

func Question(p puzzle.Puzzle, text string, h []game.QA) (agent.Request, error) {
	return agent.NewRequest(prompt.Question, prompt.AskSchema, memory.Input(p, text, h))
}

package evaluator

import (
	"turtle/internal/agent"
	"turtle/internal/agent/memory"
	"turtle/internal/agent/prompt"
	"turtle/internal/domain/puzzle"
)

func Solution(p puzzle.Puzzle, text string) (agent.Request, error) {
	// Only the player's current submission counts toward the final score.
	return agent.NewRequest(prompt.Solution, prompt.SolveSchema, memory.Input(p, text, nil))
}

package memory

import (
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
)

func Input(p puzzle.Puzzle, text string, history []game.QA) map[string]any {
	data := map[string]any{"surface": p.Surface, "solution": p.Solution, "facts": p.Facts, "player": text}
	if len(history) > 0 {
		data["history"] = history[max(0, len(history)-6):]
	}
	return data
}

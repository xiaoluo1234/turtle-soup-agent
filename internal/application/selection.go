package application

import (
	"math/rand/v2"
	"turtle/internal/domain/puzzle"
)

func (t *table) pick(entries []puzzle.Entry, cmd Command) (puzzle.Entry, bool) {
	var pool []puzzle.Entry
	for _, e := range entries {
		if cmd.Difficulty != "" && e.Difficulty != cmd.Difficulty {
			continue
		}
		if cmd.PuzzleID != "" {
			if cmd.PuzzleID == e.ID {
				return e, true
			}
			continue
		}
		pool = append(pool, e)
	}
	if len(pool) == 0 {
		return puzzle.Entry{}, false
	}
	unseen := func() []puzzle.Entry {
		var choices []puzzle.Entry
		for _, e := range pool {
			if !t.seen[e.ID] {
				choices = append(choices, e)
			}
		}
		return choices
	}
	choices := unseen()
	if len(choices) == 0 {
		for _, e := range pool {
			delete(t.seen, e.ID)
		}
		for _, e := range pool {
			if len(pool) == 1 || e.ID != t.previous {
				choices = append(choices, e)
			}
		}
	}
	if cmd.Random {
		return choices[rand.IntN(len(choices))], true
	}
	return choices[0], true
}

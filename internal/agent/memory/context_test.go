package memory

import (
	"testing"

	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
)

func TestRecentHistory(t *testing.T) {
	h := make([]game.QA, 9)
	h[3].Question = "oldest included"
	got := Input(puzzle.Puzzle{}, "", h)["history"].([]game.QA)
	if len(got) != 6 || got[0] != h[3] {
		t.Fatal(got)
	}
}

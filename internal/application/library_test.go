package application

import (
	"testing"
	"turtle/internal/domain/puzzle"
)

func TestPublication(t *testing.T) {
	ctx := t.Context()
	lib, _ := OpenLibrary(ctx, nil, nil)
	e := puzzle.Entry{Puzzle: puzzle.Puzzle{Title: "失物", Surface: "汤面", Solution: "汤底", Pass: 80}}
	if lib.Apply(ctx, Edit{Items: []puzzle.Entry{e, e}}) == nil || len(lib.Snapshot().Items) != 0 {
		t.Fatal("partial batch")
	}
	if err := lib.Apply(ctx, Edit{Items: []puzzle.Entry{e}}); err != nil {
		t.Fatal(err)
	}
	if len(lib.Published()) != 0 {
		t.Fatal("draft leaked")
	}
	e = lib.Snapshot().Items[0]
	e.Published = true
	op := Edit{Version: 1, Items: []puzzle.Entry{e}}
	if lib.Apply(ctx, op) == nil {
		t.Fatal("empty facts published")
	}
	op.Items[0].Facts = []puzzle.Fact{{Text: "核心", Core: true, Weight: 100}}
	if err := lib.Apply(ctx, op); err != nil {
		t.Fatal(err)
	}
	if lib.Apply(ctx, op) == nil {
		t.Fatal("stale edit")
	}
	snapshot := lib.Published()[0]
	if lib.Apply(ctx, Edit{Version: 2, Delete: e.ID}) == nil {
		t.Fatal("deleted published puzzle")
	}
	op.Version = 2
	op.Items[0].Published = false
	if err := lib.Apply(ctx, op); err != nil {
		t.Fatal(err)
	}
	if len(lib.Published()) != 0 || !snapshot.Published {
		t.Fatal("unpublish changed old snapshot")
	}
}
func TestSelectionCycle(t *testing.T) {
	tab := table{seen: map[string]bool{}}
	items := []puzzle.Entry{{ID: "a", Difficulty: "困难"}, {ID: "b", Difficulty: "困难"}, {ID: "c", Difficulty: "普通"}}
	for i := 0; i < 10; i++ {
		e, ok := tab.pick(items, Command{Random: true, Difficulty: "困难"})
		if !ok || e.ID == "c" || e.ID == tab.previous {
			t.Fatal("selection repeated or ignored filter")
		}
		tab.seen[e.ID] = true
		tab.previous = e.ID
	}
	if _, ok := tab.pick(items, Command{PuzzleID: "x"}); ok {
		t.Fatal("unknown selection")
	}
}

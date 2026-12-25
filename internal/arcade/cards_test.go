package arcade

import (
	"slices"
	"testing"
)

func TestHands(t *testing.T) {
	for _, tc := range []struct {
		cards []int
		kind  string
	}{
		{[]int{0, 4, 8, 12, 16}, "顺子"},
		{[]int{32, 36, 40, 44, 48}, ""},
		{[]int{0, 1, 4, 5, 8, 9}, "连对"},
		{[]int{0, 1, 2, 4, 5, 6, 8, 12}, "飞机带单"},
		{[]int{0, 1, 2, 4, 5, 6, 8, 9, 12, 13}, "飞机带对"},
		{[]int{0, 1, 2, 3, 4, 5}, "四带二"},
		{[]int{52, 53}, "王炸"},
	} {
		if got := classify(tc.cards).kind; got != tc.kind {
			t.Fatalf("%v: %s", tc, got)
		}
	}
}
func TestCompleteGames(t *testing.T) {
	for range 100 {
		r := room{game: "cards", people: []*player{{name: "test", out: make(chan []byte, 128)}}}
		r.start()
		for step := 0; r.Phase != "end"; step++ {
			if step > 100 || r.Turn != 0 {
				t.Fatal("stuck", r)
			}
			a := action{Kind: "bid", Bid: 3}
			if r.Phase == "play" {
				a = action{Kind: "play", Cards: suggest(r.hands[0], r.last)}
				if len(a.Cards) == 0 {
					a.Kind = "pass"
				}
				if !slices.IsSorted(r.hands[0]) {
					t.Fatal("unsorted")
				}
			}
			if msg := r.act(r.people[0], a); msg != "" {
				t.Fatal(msg)
			}
		}
	}
}

package game

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"turtle/internal/domain/puzzle"
)

func sample(t *testing.T) puzzle.Puzzle {
	b, e := os.ReadFile("../../../puzzles/lighthouse.json")
	var p puzzle.Puzzle
	if e != nil || json.Unmarshal(b, &p) != nil || p.Validate() != nil {
		t.Fatal("puzzle")
	}
	return p
}

func TestScore(t *testing.T) {
	for _, v := range []struct {
		grade       string
		idx         int
		chain, pass bool
	}{
		{"MISSING", 0, true, true}, {"PARTIAL", 2, true, false}, {"CONTRADICTED", 4, true, false}, {"MATCHED", 0, false, false},
	} {
		s := Session{Puzzle: sample(t), Playing: true}
		d := Decision{Grades: []string{"MATCHED", "MATCHED", "MATCHED", "MATCHED", "MATCHED"}, Causal: &v.chain}
		d.Grades[v.idx] = v.grade
		reply, e := s.SubmitSolution("A", d)
		if e != nil || s.Playing == v.pass || strings.Contains(reply, s.Puzzle.Solution) != v.pass {
			t.Fatal(reply)
		}
	}
}

func TestInvalidDecisionDoesNotMutateSession(t *testing.T) {
	var s Session
	if _, err := s.Start(sample(t), "A"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordAnswer("A", "问题", Decision{Answer: "YES", Discover: []int{1, 99}}); err == nil || len(s.Found) != 0 || len(s.History) != 0 {
		t.Fatal("invalid facts persisted")
	}
	if _, err := s.SubmitSolution("A", Decision{}); err == nil || !s.Playing || s.Attempts != 0 {
		t.Fatal("invalid attempt counted")
	}
}

package game

import "testing"

func TestRanking(t *testing.T) {
	var s Session
	p := sample(t)
	if _, err := s.Start(p, "spectator"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		user, question string
		d              Decision
	}{
		{"A", "灯", Decision{Answer: "NO", Discover: []int{1, 1, 2}}},
		{"A", "其他", Decision{Answer: "UNKNOWN"}},
		{"B", "灯塔", Decision{Answer: "YES", Discover: []int{2}}},
		{"C", "无关", Decision{Answer: "IRRELEVANT"}},
	} {
		if _, err := s.RecordAnswer(q.user, q.question, q.d); err != nil {
			t.Fatal(err)
		}
	}
	causal := true
	d := Decision{Grades: []string{"MATCHED", "MATCHED", "MISSING", "MISSING", "MISSING"}, Causal: &causal}
	if _, err := s.SubmitSolution("A", d); err != nil {
		t.Fatal(err)
	}
	d.Grades[0] = "MISSING"
	if _, err := s.SubmitSolution("A", d); err != nil {
		t.Fatal(err)
	}
	if s.Ranking() != nil {
		t.Fatal("early ranking")
	}
	for i := range d.Grades {
		d.Grades[i] = "MATCHED"
	}
	if _, err := s.SubmitSolution("D", d); err != nil {
		t.Fatal(err)
	}
	rows := s.Ranking()
	if len(rows) != 4 || rows[0] != (Standing{ID: "A", Performance: Performance{Questions: 2, Hits: 1, Attempts: 2, Best: 45}, Value: 45, Precision: 50, Total: 46, Rank: 1}) || rows[1].Total != 40 || rows[2].Rank != 3 || rows[3].Rank != 3 || rows[2].Total != 0 {
		t.Fatalf("%+v", rows)
	}
	if _, err := s.Start(p, "A"); err != nil || len(s.Stats) != 0 || len(s.Found) != 0 {
		t.Fatal("scores carried over")
	}
}

package application

import (
	"context"
	"encoding/json"
	"testing"
	"time"
	"turtle/internal/agent/intent"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
	"turtle/internal/domain/room"
	"turtle/internal/infrastructure/persistence/memory"
)

type rankingJudge struct{}

func (rankingJudge) Evaluate(_ context.Context, _ puzzle.Puzzle, _ []game.QA, kind intent.Kind, _ string) (game.Decision, error) {
	if kind == intent.Solve {
		causal := true
		return game.Decision{Grades: []string{"MATCHED"}, Causal: &causal}, nil
	}
	return game.Decision{Answer: "NO", Discover: []int{1}}, nil
}

func TestRoomRanking(t *testing.T) {
	p := puzzle.Puzzle{Title: "题", Surface: "面", Solution: "底", Pass: 80, Facts: []puzzle.Fact{{Text: "事实", Weight: 100}}}
	lib, err := OpenLibrary(t.Context(), []puzzle.Puzzle{p}, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := NewRestrictedRooms(t.Context(), Service{Repo: memory.New(), Judge: rankingJudge{}}, lib, Access{Password: "test"})
	connect := func(cmd Command) *Client {
		c, err := h.Connect(cmd)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	a := connect(Command{Kind: "create", Name: "甲", Password: "test"})
	b := connect(Command{Kind: "join", Name: "乙", Code: a.table.Code, Invite: a.table.invite})
	wait := func(c *Client, phase string, round, questions int) room.View {
		t.Helper()
		timeout := time.After(3 * time.Second)
		for {
			select {
			case raw := <-c.Out:
				var data struct{ State room.View }
				if err := json.Unmarshal(raw, &data); err != nil {
					t.Fatal(err)
				}
				v := data.State
				if v.Phase != "finished" && len(v.Ranking) > 0 {
					t.Fatal("early ranking")
				}
				if v.Phase == phase && v.Round == round && v.Busy == "" && v.Questions == questions {
					return v
				}
			case <-timeout:
				t.Fatal("snapshot timeout")
			}
		}
	}
	act := func(c *Client, kind, text string) {
		h.mu.Lock()
		c.last, c.table.lastAI = time.Time{}, time.Time{}
		h.mu.Unlock()
		h.Act(c, Command{Kind: kind, Text: text})
	}
	act(a, "start", "")
	wait(a, "playing", 1, 0)
	act(b, "ask", "是吗")
	wait(b, "playing", 1, 1)
	act(a, "ask", "是吗")
	// The cached reply must not add a question or award the discovery again.
	for len(wait(a, "playing", 1, 1).Events) < 4 {
	}
	act(a, "solve", "推理")
	for _, c := range []*Client{a, b} {
		v := wait(c, "finished", 1, 1)
		if v.Winner != "甲" || len(v.Ranking) != 2 || v.Ranking[0].Name != "乙" || v.Ranking[0].Total != 60 || v.Ranking[1].Name != "甲" || v.Ranking[1].Total != 40 || v.Ranking[1].Questions != 0 {
			t.Fatalf("%+v", v.Ranking)
		}
	}
	h.Disconnect(a, true)
	h.Disconnect(b, false)
	resumed := connect(Command{Kind: "join", Code: b.table.Code, Token: b.token})
	if got := wait(resumed, "finished", 1, 1).Ranking; len(got) != 2 || got[1].Name != "甲" {
		t.Fatal(got)
	}
	act(resumed, "start", "")
	wait(resumed, "playing", 2, 0)
}

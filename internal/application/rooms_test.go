package application

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"turtle/internal/domain/puzzle"
	"turtle/internal/domain/room"
	"turtle/internal/infrastructure/persistence/memory"
)

func latest(t *testing.T, c *Client) room.View {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case raw := <-c.Out:
			if strings.Contains(string(raw), "SECRET") {
				t.Fatal("leak")
			}
			var v struct{ State room.View }
			if json.Unmarshal(raw, &v) == nil && v.State.Code != "" && v.State.Busy == "" && v.State.Phase == "playing" {
				return v.State
			}
		case <-timeout:
			t.Fatal("no snapshot")
		}
	}
}
func TestWebRoom(t *testing.T) {
	p := puzzle.Puzzle{Title: "标题", Surface: "谜面", Solution: "SECRET", Facts: []puzzle.Fact{{Text: "SECRET", Weight: 100, Hint: "提示"}}, HintLimit: 1, HintOrder: []int{1}, Pass: 80}
	lib, _ := OpenLibrary(t.Context(), []puzzle.Puzzle{p}, nil)
	h := NewRooms(t.Context(), Service{Repo: memory.New(), Judge: &countingJudge{}}, lib, Access{})
	a, err := h.Connect(Command{Kind: "create", Name: "甲"})
	if err != nil {
		t.Fatal(err)
	}
	code := a.table.Code
	if _, err := h.Connect(Command{Kind: "join", Name: "乙", Code: code}); err == nil {
		t.Fatal("missing invitation accepted")
	}
	b, err := h.Connect(Command{Kind: "join", Name: "乙", Code: code, Invite: a.table.invite})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = h.Connect(Command{Kind: "join", Code: code, Token: a.id}); err == nil {
		t.Fatal("id accepted as token")
	}
	id := lib.Published()[0].ID
	h.Act(b, Command{Kind: "recommend", PuzzleID: "unknown"})
	if len(a.table.Recommendations) != 0 {
		t.Fatal("accepted unknown puzzle")
	}
	b.last = time.Time{}
	h.Act(b, Command{Kind: "recommend", PuzzleID: id})
	if a.table.Recommendations[b.id] != id {
		t.Fatal("missing guest recommendation")
	}
	b.last = time.Time{}
	h.Act(b, Command{Kind: "start", PuzzleID: id})
	b.last = time.Time{}
	if latest(t, b).Surface != "谜面" || latest(t, a).Surface != "谜面" {
		t.Fatal("start")
	}
	h.Act(b, Command{Kind: "hint"})
	if latest(t, a).Hints != 1 || latest(t, b).Hints != 1 {
		t.Fatal("round")
	}
	h.mu.Lock()
	b.last = time.Time{}
	h.mu.Unlock()
	h.Act(b, Command{Kind: "ask", Text: "他在船上吗？"})
	v1 := latest(t, a)
	want := room.Clue{Question: "他在船上吗？", Name: "乙", QuestionNo: 1}
	if len(v1.Events) != 4 || v1.Events[0].QuestionNo != 0 || v1.Events[1].ReplyTo != "" ||
		v1.Events[2].QuestionNo != 1 || v1.Events[3].QuestionNo != 1 || v1.Events[3].ReplyTo != "乙" {
		t.Fatalf("wrong question reference: %+v", v1.Events)
	}
	if len(v1.Clues) != 1 || v1.Clues[0] != want {
		t.Fatalf("unexpected shared clues: %+v", v1.Clues)
	}
	h.Disconnect(b, false)
	b2, err := h.Connect(Command{Kind: "join", Code: code, Token: b.token})
	if err != nil || b2.id != b.id {
		t.Fatal("resume")
	}
	v := latest(t, b2)
	if len(v.Events) != 4 || v.Events[3] != v1.Events[3] || len(v.Clues) != 1 || v.Clues[0] != want {
		t.Fatal("lost clue on reconnect")
	}
	if len(v.Players) != 2 {
		t.Fatal("ghost seat")
	}
	h.Disconnect(a, true)
	if latest(t, b2).Host != b.id {
		t.Fatal("transfer")
	}
	h.mu.Lock()
	for range 105 {
		b2.table.Add("chat", "甲", "讨论")
	}
	h.mu.Unlock()
	late, err := h.Connect(Command{Kind: "join", Code: code, Invite: b2.table.invite, Name: "丙"})
	if err != nil {
		t.Fatal(err)
	}
	history := latest(t, late)
	if len(history.Events) != 109 || history.Events[0] != v.Events[0] || history.Events[3] != v.Events[3] || len(history.Clues) != 1 {
		t.Fatal("late join lost history")
	}
}

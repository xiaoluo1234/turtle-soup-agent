package arcade

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"turtle/internal/agent"
)

type wordModel func(context.Context, agent.Request) (json.RawMessage, error)

func (f wordModel) Generate(ctx context.Context, req agent.Request) (json.RawMessage, error) {
	return f(ctx, req)
}

func TestDrawWord(t *testing.T) {
	recent := []string{"雨伞", "香蕉"}
	for _, raw := range []string{`{"word":"吹风机"}`, `{"word":"雨伞"}`, `{"word":"猫"}`, `{"word":"猫咪!"}`, `{"word":"一只小花猫"}`, `bad`, ""} {
		model := wordModel(func(_ context.Context, req agent.Request) (json.RawMessage, error) {
			var input struct {
				Category string
				Recent   []string
			}
			if json.Unmarshal(req.Input, &input) != nil || !slices.Contains(categories, input.Category) || !slices.Equal(input.Recent, recent) || req.Temperature <= 0 {
				t.Fatal("invalid generation request")
			}
			if raw == "" {
				return nil, context.DeadlineExceeded
			}
			return json.RawMessage(raw), nil
		})
		got := drawWord(t.Context(), model, recent)
		if raw == `{"word":"吹风机"}` {
			if got != "吹风机" {
				t.Fatal(got)
			}
		} else if !slices.Contains(fallbackWords, got) || slices.Contains(recent, got) {
			t.Fatalf("invalid fallback for %q: %s", raw, got)
		}
	}
}

func TestDrawResetCancelsGeneration(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	h := New("", wordModel(func(ctx context.Context, _ agent.Request) (json.RawMessage, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return nil, ctx.Err()
	}))
	host := &player{out: make(chan []byte, 8)}
	r := &room{game: "draw", people: []*player{host, {out: make(chan []byte, 8)}}}
	r.reset()
	h.mu.Lock()
	start := action{Kind: "start"}
	if h.handle(r, host, start) != "" || r.Phase != "generating" || h.handle(r, host, start) == "" {
		t.Error("expected one pending generation")
	}
	h.mu.Unlock()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("model not called")
	}
	h.mu.Lock()
	r.reset()
	h.mu.Unlock()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("request not canceled")
	}
}

func TestRoomNeverReusesSkippedWords(t *testing.T) {
	// The model repeats its first answer until every fallback is exhausted.
	calls := 0
	total := len(fallbackWords) + 1
	h := New("", wordModel(func(_ context.Context, req agent.Request) (json.RawMessage, error) {
		calls++
		var input struct{ Recent []string }
		if json.Unmarshal(req.Input, &input) != nil || len(input.Recent) > 10 {
			t.Error("unbounded word prompt")
		}
		if calls > total+1 {
			return json.RawMessage(`{"word":"电饭锅"}`), nil
		}
		return json.RawMessage(`{"word":"吹风机"}`), nil
	}))
	host := &player{out: make(chan []byte, 16)}
	guest := &player{out: make(chan []byte, 5*(total+2))}
	r := &room{game: "draw", people: []*player{host, guest}}
	r.reset()
	start := func() {
		t.Helper()
		h.mu.Lock()
		defer h.mu.Unlock()
		if msg := h.handle(r, host, action{Kind: "start"}); msg != "" {
			t.Fatal(msg)
		}
	}
	wait := func() {
		t.Helper()
		timeout := time.After(2 * time.Second)
		for {
			select {
			case raw := <-host.out:
				var event struct{ Phase, Error string }
				if err := json.Unmarshal(raw, &event); err != nil {
					t.Fatal(err)
				}
				if event.Phase == "draw" || event.Error != "" {
					return
				}
			case <-timeout:
				t.Fatal("generation did not finish")
			}
		}
	}
	seen := map[string]bool{}
	for i := range total {
		start()
		wait()
		h.mu.Lock()
		if r.Phase != "draw" || r.word == "" || seen[r.word] || i == 0 && r.word != "吹风机" {
			t.Fatalf("round %d: unexpected word %q", i+1, r.word)
		}
		seen[r.word] = true
		msg := h.handle(r, r.people[r.Turn], action{Kind: "skip"})
		h.mu.Unlock()
		if msg != "" {
			t.Fatal(msg)
		}
	}
	start()
	wait()
	h.mu.Lock()
	if r.Phase != "wait" || r.Round != total || r.word != "" {
		t.Fatal("exhaustion must return to waiting without consuming a turn")
	}
	h.mu.Unlock()
	start()
	wait()
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.word != "电饭锅" || r.Round != total+1 || r.Turn != total%2 {
		t.Fatal("retry did not preserve painter or pick the new word")
	}
}

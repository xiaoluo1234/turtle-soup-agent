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

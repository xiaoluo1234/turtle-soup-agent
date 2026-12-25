package integration

import (
	"context"
	"encoding/json"
	"strings"

	"turtle/internal/agent"
	"turtle/internal/agent/prompt"
	"turtle/internal/domain/game"
)

type fixtureModel struct{}

func (fixtureModel) Generate(_ context.Context, r agent.Request) (json.RawMessage, error) {
	var data struct{ Player string }
	if err := json.Unmarshal(r.Input, &data); err != nil {
		return nil, err
	}
	return json.Marshal(decide(r.Prompt == prompt.Solution, data.Player))
}

// Deterministic responses for the lighthouse fixture.
func decide(solve bool, text string) game.Decision {
	if solve {
		ok := text == "看守人关闭灯塔导航灯，船只失去指引触礁沉没，多人死亡"
		grades := []string{"MISSING", "MISSING", "MISSING", "MISSING", "MISSING"}
		if ok {
			for i := range grades {
				grades[i] = "MATCHED"
			}
		}
		return game.Decision{Grades: grades, Causal: &ok}
	}
	switch strings.TrimRight(text, "?？") {
	case "他是灯塔看守人吗":
		return game.Decision{Answer: "YES", Discover: []int{1}}
	case "他是故意杀人吗":
		return game.Decision{Answer: "NO"}
	}
	return game.Decision{Answer: "UNKNOWN"}
}

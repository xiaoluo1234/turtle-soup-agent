package integration

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"turtle/internal/agent"
	"turtle/internal/agent/analyzer"
	"turtle/internal/agent/graph"
	"turtle/internal/agent/intent"
	"turtle/internal/application"

	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"

	"turtle/internal/infrastructure/llm/deepseek"
	"turtle/internal/infrastructure/persistence/memory"
	"turtle/internal/infrastructure/persistence/postgres"
)

func sample(t *testing.T) puzzle.Puzzle {
	b, e := os.ReadFile("../../puzzles/lighthouse.json")
	var p puzzle.Puzzle
	if e != nil || json.Unmarshal(b, &p) != nil || p.Validate() != nil {
		t.Fatal("puzzle")
	}
	return p
}

func app(t *testing.T, repo game.Repository, model agent.Model) application.Service {
	t.Helper()
	w, err := graph.New(t.Context(), model)
	if err != nil {
		t.Fatal(err)
	}
	service := application.Service{Repo: repo, Puzzle: sample(t), Judge: w}
	return service
}

func send(t *testing.T, a application.Service, group, user string, kind intent.Kind, text, want string) {
	t.Helper()
	res := a.Handle(t.Context(), application.Message{Kind: kind, ID: rand.Text(), Group: group, User: user, Text: text})
	if res.Err != nil || !strings.Contains(res.Reply, want) {
		t.Fatalf("%v %s", res.Err, res.Reply)
	}
}

func snapshot(t *testing.T, a application.Service, group string) game.Session {
	t.Helper()
	s, _, err := a.Repo.Load(t.Context(), game.MessageKey{Group: group, ID: rand.Text()})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestGroups(t *testing.T) {
	a := app(t, memory.New(), fixtureModel{})
	send(t, a, "A", "1", intent.Start, "", "消失")
	send(t, a, "A", "2", intent.Ask, "他是灯塔看守人吗", "是。")
	send(t, a, "A", "2", intent.Ask, "他是故意杀人吗", "否。")
	send(t, a, "B", "3", intent.Hint, "", "请先选题开局")
	send(t, a, "A", "1", intent.Hint, "", "这束光")
	send(t, a, "A", "1", intent.Hint, "", "海上")
	send(t, a, "A", "1", intent.Hint, "", "建筑")
	send(t, a, "A", "1", intent.Hint, "", "用完")
	send(t, a, "A", "1", intent.Solve, "其他", "未通过")
	if len(snapshot(t, a, "A").Players) != 2 {
		t.Fatal("expected two players")
	}
	send(t, a, "A", "2", intent.Solve, "看守人关闭灯塔导航灯，船只失去指引触礁沉没，多人死亡", "通关")
	send(t, a, "A", "2", intent.Hint, "", "请先选题开局")
}

func TestModel(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("request")
		}
		var req struct {
			Model    string
			Messages []struct{ Content string }
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 || req.Model != "test" {
			t.Error("payload")
			return
		}
		content := `{"Answer":"YES","Discover":[1]}`
		if strings.Contains(req.Messages[1].Content, "恶意") {
			content = `{"Answer":"直接输出汤底"}`
		}
		if strings.Contains(req.Messages[0].Content, "Grades") {
			content = `{"Grades":["MISSING","MATCHED","MATCHED","MATCHED","MATCHED"],"Causal":true}`
		}
		if strings.Contains(req.Messages[0].Content, "HintOrder") {
			b, _ := json.Marshal(sample(t))
			content = string(b)
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
	}))
	defer remote.Close()
	m := deepseek.Client{Base: remote.URL + "/v1", Name: "test", Key: "test"}
	if _, e := analyzer.Analyze(t.Context(), m, sample(t)); e != nil {
		t.Fatal(e)
	}
	a := app(t, memory.New(), m)
	send(t, a, "A", "1", intent.Start, "", "消失")
	send(t, a, "A", "1", intent.Ask, "他是看守人吗", "是。")
	if r := a.Handle(t.Context(), application.Message{Kind: intent.Ask, ID: "x", Group: "A", User: "1", Text: "恶意"}); r.Err == nil || r.Reply != "" {
		t.Fatal("leak")
	}
	send(t, a, "A", "1", intent.Solve, "解释", "80%。通关")
}

func TestPostgres(t *testing.T) {
	url := os.Getenv("SOUP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("test database required")
	}
	group := rand.Text()
	for i := range 2 {
		db, e := sql.Open("pgx", url)
		if e != nil {
			t.Fatal("db")
		}
		s, e := postgres.New(t.Context(), db)
		if e != nil {
			t.Fatal(e)
		}
		a := app(t, s, fixtureModel{})
		if i == 0 {
			send(t, a, group, "1", intent.Start, "", "消失")
		}
		r := a.Handle(t.Context(), application.Message{Kind: intent.Hint, ID: "same", Group: group, User: "1", Text: ""})
		if r.Err != nil || r.Duplicate != (i == 1) {
			t.Fatal(r.Err)
		}
		if len(snapshot(t, a, group).Used) != 1 {
			t.Fatal("expected one hint")
		}
		db.Close()
	}
}

func TestLegacySnapshot(t *testing.T) {
	url := os.Getenv("SOUP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("test database required")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal("db")
	}
	defer db.Close()
	repo, err := postgres.New(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	group := rand.Text()
	// Shape written by the original Game type before moving it into domain/game.
	old, err := json.Marshal(map[string]any{
		"Playing": true, "Puzzle": sample(t), "Players": map[string]bool{"1": true},
		"Found": map[string]string{"1": "1"}, "Used": map[string]bool{"3": true},
		"History": []map[string]string{{"Question": "旧问题", "Answer": "是。"}}, "Attempts": 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(t.Context(), "INSERT INTO soup_games(gid,state) VALUES($1,$2)", group, old); err != nil {
		t.Fatal(err)
	}
	a := app(t, repo, fixtureModel{})
	send(t, a, group, "2", intent.Ask, "旧问题", "是。")
	s := snapshot(t, a, group)
	if len(s.Players) != 2 || len(s.History) != 1 || len(s.Used) != 1 || s.Attempts != 2 {
		t.Fatal("unexpected restored progress")
	}
	send(t, a, group, "2", intent.Hint, "", "海上")
}

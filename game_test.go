package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func puzzle(t *testing.T) Puzzle {
	b, e := os.ReadFile("puzzle.json")
	var p Puzzle
	if e != nil || json.Unmarshal(b, &p) != nil || p.valid() != nil {
		t.Fatal("puzzle")
	}
	return p
}
func app(t *testing.T, s *Store, j Judge) *Server {
	p, e := workflow(puzzle(t), j)
	if e != nil {
		t.Fatal(e)
	}
	return start(t.Context(), p, s, "test")
}
func send(t *testing.T, a *Server, group, user, text, want string) {
	t.Helper()
	res := a.handle(t.Context(), Message{rand.Text(), group, user, text, true})
	if res.err != nil || !strings.Contains(res.Reply, want) {
		t.Fatalf("%v %s", res.err, res.Reply)
	}
}
func TestGroups(t *testing.T) {
	a := app(t, &Store{}, demo)
	send(t, a, "A", "1", "开局", "消失")
	send(t, a, "A", "2", "他是灯塔看守人吗", "是。")
	send(t, a, "A", "2", "他是故意杀人吗", "否。")
	send(t, a, "B", "3", "进度", "请先")
	send(t, a, "A", "1", "提示", "这束光")
	send(t, a, "A", "1", "提示", "海上")
	send(t, a, "A", "1", "提示", "建筑")
	send(t, a, "A", "1", "提示", "用完")
	send(t, a, "A", "1", "还原 其他", "未通过")
	send(t, a, "A", "2", "进度", "玩家 2 人")
	send(t, a, "A", "2", "我来还原 看守人关闭灯塔导航灯，船只失去指引触礁沉没，多人死亡", "通关")
	send(t, a, "A", "2", "提示", "请先")
}
func TestScore(t *testing.T) {
	for _, v := range []struct {
		grade       string
		idx         int
		chain, pass bool
	}{
		{"MISSING", 0, true, true}, {"PARTIAL", 2, true, false}, {"CONTRADICTED", 4, true, false}, {"MATCHED", 0, false, false},
	} {
		s := Game{Puzzle: puzzle(t), Playing: true}
		d := Decision{Grades: []string{"MATCHED", "MATCHED", "MATCHED", "MATCHED", "MATCHED"}, Causal: &v.chain}
		d.Grades[v.idx] = v.grade
		reply, e := s.score(d)
		if e != nil || s.Playing == v.pass || strings.Contains(reply, s.Puzzle.Solution) != v.pass {
			t.Fatal(reply)
		}
	}
}
func TestConcurrent(t *testing.T) {
	a := app(t, &Store{}, demo)
	send(t, a, "A", "1", "开局", "消失")
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if r := a.handle(t.Context(), Message{"same", "A", "1", "提示", true}); r.err != nil {
				t.Error(r.err)
			}
		})
	}
	wg.Wait()
	send(t, a, "A", "1", "进度", "1/3")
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
			b, _ := json.Marshal(puzzle(t))
			content = string(b)
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
	}))
	defer remote.Close()
	m := Model{Base: remote.URL + "/v1", Name: "test", Key: "test"}
	if _, e := m.analyze(t.Context(), puzzle(t)); e != nil {
		t.Fatal(e)
	}
	a := app(t, &Store{}, m.judge)
	send(t, a, "A", "1", "开局", "消失")
	send(t, a, "A", "1", "他是看守人吗", "是。")
	if r := a.handle(t.Context(), Message{"x", "A", "1", "恶意", true}); r.err == nil || r.Reply != "" {
		t.Fatal("leak")
	}
	send(t, a, "A", "1", "还原 解释", "80%。通关")
}
func TestBridge(t *testing.T) {
	a := app(t, &Store{}, demo)
	for _, v := range []struct {
		key, body, want string
		code            int
	}{
		{"invalid", "{}", "", 401}, {"test", "{}", `"Reply":""`, 200}, {"test", `{"ID":"a","Group":"A","User":"1","Mentioned":true,"Text":"开局"}`, "消失", 200},
	} {
		r := httptest.NewRequest("POST", "/message", strings.NewReader(v.body))
		r.Header.Set("Authorization", "Bearer "+v.key)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != v.code || !strings.Contains(w.Body.String(), v.want) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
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
		s := &Store{db: db}
		if e = s.init(context.Background()); e != nil {
			t.Fatal(e)
		}
		a := app(t, s, demo)
		if i == 0 {
			send(t, a, group, "1", "开局", "消失")
		}
		r := a.handle(t.Context(), Message{"same", group, "1", "提示", true})
		if r.err != nil || r.Duplicate != (i == 1) {
			t.Fatal(r.err)
		}
		send(t, a, group, "1", "进度", "1/3")
		db.Close()
	}
}

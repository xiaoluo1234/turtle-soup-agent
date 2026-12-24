package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/cloudwego/eino/compose"
	"strings"
)

type Fact struct {
	Text, Hint string
	Weight     int
	Core       bool
}
type Puzzle struct {
	Title, Surface, Solution string
	Facts                    []Fact
	HintOrder                []int
	HintLimit, Pass          int
}

var invalid = errors.New("题目或判定格式不合法")

func (p Puzzle) valid() error {
	sum := 0
	if p.Title == "" || p.Surface == "" || p.Solution == "" || p.Pass < 1 || p.Pass > 100 || p.HintLimit < 0 || p.HintLimit > len(p.HintOrder) {
		return invalid
	}
	for _, f := range p.Facts {
		if f.Weight < 1 || f.Text == "" {
			return invalid
		}
		sum += f.Weight
	}
	seen := map[int]bool{}
	for _, i := range p.HintOrder {
		if i < 1 || i > len(p.Facts) || seen[i] || p.Facts[i-1].Hint == "" {
			return invalid
		}
		seen[i] = true
	}
	if sum != 100 {
		return invalid
	}
	return nil
}

type Message struct {
	ID, Group, User, Text string
	Mentioned             bool
}
type QA struct{ Question, Answer string }
type Game struct {
	Playing  bool
	Puzzle   Puzzle
	Players  map[string]bool
	Found    map[int]string
	Used     map[int]bool
	History  []QA
	Attempts int
}
type Decision struct {
	Answer   string
	Discover []int
	Grades   []string
	Causal   *bool
}
type Turn struct {
	Game          *Game
	Msg           Message
	Intent, Reply string
	Decision      Decision
}
type Judge func(context.Context, *Turn) (Decision, error)
type Play func(context.Context, *Turn) (*Turn, error)

func workflow(p Puzzle, j Judge) (Play, error) {
	g := compose.NewGraph[*Turn, *Turn]()
	route := func(ctx context.Context, t *Turn) (*Turn, error) {
		s, m := t.Game, t.Msg
		switch {
		case strings.HasPrefix(m.Text, "开始游戏") || m.Text == "开局":
			if !s.Playing {
				*s = Game{Playing: true, Puzzle: p, Players: map[string]bool{}, Found: map[int]string{}, Used: map[int]bool{}}
			}
			s.Players[m.User] = true
			t.Reply = fmt.Sprintf("《%s》%s\n直接提问，或发送「提示」「进度」「我来还原 + 推理」。", s.Puzzle.Title, s.Puzzle.Surface)
		case !s.Playing:
			t.Reply = "请先发送「开始游戏」。"
		default:
			s.Players[m.User] = true
			switch m.Text {
			case "提示", "给个提示", "我要提示", "给我提示":
				t.Reply = s.hint()
			case "进度", "查询进度":
				t.Reply = fmt.Sprintf("玩家 %d 人，已问 %d 次，已用提示 %d/%d，尝试还原 %d 次。", len(s.Players), len(s.History), len(s.Used), s.Puzzle.HintLimit, s.Attempts)
			default:
				t.Intent = "ask"
				for _, prefix := range []string{"我来还原", "提交答案", "还原", "我的推理是"} {
					if strings.HasPrefix(m.Text, prefix) {
						t.Intent = "solve"
						t.Msg.Text = strings.TrimLeft(strings.TrimPrefix(m.Text, prefix), " ，,：:")
						if t.Msg.Text == "" {
							t.Reply = "请在还原指令后写出推理。"
						}
						break
					}
				}
				if t.Intent == "ask" {
					for _, q := range s.History {
						if q.Question == m.Text {
							t.Reply = q.Answer
							break
						}
					}
				}
			}
		}
		return t, nil
	}
	judge := func(ctx context.Context, t *Turn) (*Turn, error) {
		if t.Reply != "" {
			return t, nil
		}
		d, err := j(ctx, t)
		t.Decision = d
		return t, err
	}
	finish := func(ctx context.Context, t *Turn) (*Turn, error) {
		if t.Reply != "" {
			return t, nil
		}
		var err error
		if t.Intent == "solve" {
			t.Reply, err = t.Game.score(t.Decision)
		} else {
			t.Reply, err = t.Game.answer(t.Msg, t.Decision)
		}
		return t, err
	}
	prev := compose.START
	for i, f := range []Play{route, judge, finish} {
		name := []string{"route", "judge", "rules"}[i]
		if err := g.AddLambdaNode(name, compose.InvokableLambda(func(c context.Context, t *Turn) (*Turn, error) { return f(c, t) })); err != nil {
			return nil, err
		}
		if err := g.AddEdge(prev, name); err != nil {
			return nil, err
		}
		prev = name
	}
	if err := g.AddEdge(prev, compose.END); err != nil {
		return nil, err
	}
	run, err := g.Compile(context.Background())
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, t *Turn) (*Turn, error) { return run.Invoke(ctx, t) }, nil
}

func (s *Game) hint() string {
	if len(s.Used) >= s.Puzzle.HintLimit {
		return "本局提示已用完。"
	}
	for _, i := range s.Puzzle.HintOrder {
		if s.Found[i] == "" && !s.Used[i] {
			s.Used[i] = true
			return fmt.Sprintf("提示 %d：%s", len(s.Used), s.Puzzle.Facts[i-1].Hint)
		}
	}
	return "已没有新的提示。"
}
func (s *Game) answer(m Message, d Decision) (string, error) {
	a := map[string]string{"YES": "是。", "NO": "否。", "UNKNOWN": "无法确定。", "IRRELEVANT": "无关。", "PARTIAL": "部分正确，请拆开提问。", "INVALID": "请提出可以用是或否回答的问题。"}[d.Answer]
	if a == "" || len(d.Discover) > 0 && (d.Answer != "YES" && d.Answer != "NO") {
		return "", invalid
	}
	for _, i := range d.Discover {
		if i < 1 || i > len(s.Puzzle.Facts) {
			return "", invalid
		}
	}
	for _, i := range d.Discover {
		if s.Found[i] == "" {
			s.Found[i] = m.User
		}
	}
	s.History = append(s.History, QA{m.Text, a})
	return a, nil
}
func (s *Game) score(d Decision) (string, error) {
	if len(d.Grades) != len(s.Puzzle.Facts) || d.Causal == nil {
		return "", invalid
	}
	points := 0
	core, conflict := true, false
	for i, f := range s.Puzzle.Facts {
		grade := d.Grades[i]
		switch grade {
		case "MATCHED":
			points += 2 * f.Weight
		case "PARTIAL":
			points += f.Weight
		case "MISSING":
		case "CONTRADICTED":
			conflict = true
		default:
			return "", invalid
		}
		if f.Core && grade != "MATCHED" {
			core = false
		}
	}
	s.Attempts++
	result := fmt.Sprintf("还原度 %d%%。", points/2)
	switch {
	case conflict:
		return result + "未通过，推理与已知事实有冲突，请继续推演。", nil
	case !*d.Causal:
		return result + "未通过，请补全从起因到结果的因果关系。", nil
	case !core || points < 2*s.Puzzle.Pass:
		return result + "未通过，请补充关键细节后继续推演。", nil
	}
	s.Playing = false
	return result + "通关！汤底：" + s.Puzzle.Solution, nil
}

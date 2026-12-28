package arcade

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
	"turtle/internal/agent"
)

type Hub struct {
	mu    sync.Mutex
	rooms map[string]*room
	model agent.Model
}

func New(model agent.Model) *Hub {
	return &Hub{rooms: map[string]*room{}, model: model}
}

type player struct {
	name  string
	score int
	out   chan []byte
	conn  *websocket.Conn
}
type stroke struct {
	Color, Width int
	Points       [][2]int
}
type action struct {
	Kind, Name, Code, Text, Difficulty string
	Bid                                int
	Cards                              []int
	Stroke                             stroke
}
type state struct {
	Levels                         []drawLevel `json:",omitempty"`
	Level                          *drawLevel  `json:",omitempty"`
	Phase, Code, Result            string
	Names, Log                     []string
	Scores                         []int
	Turn, Lord, By, Round, Letters int
	Counts                         [3]int
	Last, Bottom                   []int
}
type room struct {
	state
	table
	people      []*player
	game, word  string
	strokes     []stroke
	wordHistory []string
	cancelWord  context.CancelFunc
}

func (r *room) log(s string) {
	r.Log = append(r.Log, s)
	if r.game != "draw" && len(r.Log) > 10 {
		r.Log = r.Log[1:]
	}
}
func (r *room) reset() {
	if r.cancelWord != nil {
		r.cancelWord()
		r.cancelWord = nil
	}
	r.state = state{Code: r.Code, Phase: "wait", Lord: -1, Round: r.Round}
	r.table = table{}
	r.word = ""
	r.strokes = nil
	for _, p := range r.people {
		r.Names = append(r.Names, p.name)
		r.Scores = append(r.Scores, p.score)
	}
}
func (r *room) start() {
	previousTurn, replay := r.Turn, r.Phase == "end"
	r.reset()
	r.Round++
	if r.game == "draw" {
		r.Phase = "choosing"
		r.Levels = drawLevels
		r.Turn = (r.Round - 1) % len(r.people)
		if replay {
			r.Turn = (previousTurn + 1) % len(r.people)
		}
	} else {
		for len(r.Names) < 3 {
			r.Names = append(r.Names, []string{"", "电脑小蓝", "电脑小橙"}[len(r.Names)])
		}
		r.deal()
		r.bots()
	}
}
func (p *player) send(v any) {
	b, _ := json.Marshal(v)
	select {
	case p.out <- b:
	default:
		p.conn.Close()
	}
}
func (r *room) broadcast() {
	for i, p := range r.people {
		word := ""
		if i == r.Turn || r.Phase == "end" {
			word = r.word
		}
		var hand, hint []int
		if r.game == "cards" {
			hand = r.hands[i]
			if i == r.Turn && r.Phase == "play" {
				hint = suggest(hand, r.last)
			}
		}
		p.send(struct {
			state
			Me, Bid    int
			Word       string
			Hand, Hint []int
		}{r.state, i, r.bid, word, hand, hint})
	}
}
func (r *room) act(p *player, a action) string {
	i := slices.Index(r.people, p)
	canStart := i == 0 || (i >= 0 && r.game == "draw" && r.Phase == "end")
	if a.Kind == "start" && canStart && (r.Phase == "wait" || r.Phase == "end") {
		if r.game == "draw" && len(r.people) < 2 {
			return "至少需要两人"
		}
		r.start()
		for _, q := range r.people {
			q.send(map[string]bool{"Clear": true})
		}
	} else if r.Phase == "choosing" {
		if i != r.Turn || a.Kind != "choose" {
			return "请等待本轮画师选择难度"
		}
		index := slices.IndexFunc(r.Levels, func(level drawLevel) bool { return level.Name == a.Difficulty })
		if index < 0 {
			return "请选择有效难度"
		}
		r.Level = &r.Levels[index]
		r.Levels = nil
		r.Phase = "generating"
	} else if r.Phase == "draw" {
		if i == r.Turn {
			switch a.Kind {
			case "stroke":
				s := a.Stroke
				if len(r.strokes) >= 1500 {
					return "画布已满，请清空后继续"
				}
				if s.Color < 0 || s.Color > 6 || s.Width < 1 || s.Width > 32 || len(s.Points) < 1 || len(s.Points) > 128 {
					return "无效笔画"
				}
				for _, xy := range s.Points {
					if xy[0] < 0 || xy[0] > 800 || xy[1] < 0 || xy[1] > 450 {
						return "超出画布"
					}
				}
				r.strokes = append(r.strokes, s)
				for _, q := range r.people {
					q.send(map[string]stroke{"Stroke": s})
				}
				return ""
			case "clear":
				r.strokes = nil
				for _, q := range r.people {
					q.send(map[string]bool{"Clear": true})
				}
				return ""
			case "skip":
				r.Result = "本轮已跳过"
				r.Phase = "end"
			default:
				return "请作画"
			}
		} else {
			text := strings.TrimSpace(a.Text)
			if a.Kind != "guess" || text == "" || utf8.RuneCountInString(text) > 32 {
				return "请输入猜词"
			}
			r.log(p.name + " · " + text)
			if text == r.word {
				p.score += r.Level.Guess
				r.people[r.Turn].score += r.Level.Artist
				r.Scores[i] = p.score
				r.Scores[r.Turn] = r.people[r.Turn].score
				r.Result = fmt.Sprintf("%s 猜对了！猜中 +%d，画师 +%d", p.name, r.Level.Guess, r.Level.Artist)
				r.Phase = "end"
			}
		}
	} else if (r.Phase == "play" || r.Phase == "bid") && i == r.Turn {
		if err := r.play(a); err != "" {
			return err
		}
		r.bots()
	} else {
		return "请等待其他玩家"
	}
	r.broadcast()
	return ""
}
func (h *Hub) join(game string, p *player, a action) (*room, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p.name = strings.TrimSpace(a.Name)
	if p.name == "" || utf8.RuneCountInString(p.name) > 12 {
		return nil, "请输入昵称"
	}
	var r *room
	if a.Kind == "create" {
		if len(h.rooms) >= 64 {
			return nil, "房间已满"
		}
		code := rand.Text()
		for h.rooms[code] != nil {
			code = rand.Text()
		}
		r = &room{game: game}
		r.Code = code
		h.rooms[code] = r
	} else {
		r = h.rooms[strings.TrimSpace(a.Code)]
		if r == nil || r.game != game {
			return nil, "请核对游戏和房间码"
		}
		if game != "draw" && r.Phase != "wait" && r.Phase != "end" {
			return nil, "游戏进行中，请在结束后加入"
		}
		if len(r.people) >= 8 || game == "cards" && len(r.people) >= 3 {
			return nil, "房间已满"
		}
		for _, q := range r.people {
			if q.name == p.name {
				return nil, "昵称已被使用"
			}
		}
	}
	r.people = append(r.people, p)
	if game == "draw" && a.Kind != "create" {
		r.Names = append(r.Names, p.name)
		r.Scores = append(r.Scores, p.score)
	} else {
		r.reset()
	}
	r.broadcast()
	// Send the canvas once, after the joining client has received its seat.
	if len(r.strokes) > 0 {
		p.send(map[string][]stroke{"Canvas": r.strokes})
	}
	return r, ""
}
func (h *Hub) Serve(c *websocket.Conn, game string, write func(*websocket.Conn, <-chan []byte)) {
	var first action
	if c.ReadJSON(&first) != nil {
		return
	}
	p := &player{conn: c, out: make(chan []byte, 64)}
	r, msg := h.join(game, p, first)
	if msg != "" {
		c.SetWriteDeadline(time.Now().Add(5 * time.Second))
		c.WriteJSON(map[string]string{"Error": msg})
		return
	}
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		i := slices.Index(r.people, p)
		r.people = slices.Delete(r.people, i, i+1)
		close(p.out)
		if len(r.people) == 0 {
			delete(h.rooms, r.Code)
			return
		}
		r.reset()
		r.log(p.name + " 离开，回到等候区")
		r.broadcast()
	}()
	go write(c, p.out)
	extend := func(string) error { return c.SetReadDeadline(time.Now().Add(time.Minute)) }
	extend("")
	c.SetPongHandler(extend)
	for {
		var a action
		if c.ReadJSON(&a) != nil || a.Kind == "leave" {
			return
		}
		h.mu.Lock()
		if err := h.handle(r, p, a); err != "" {
			p.send(map[string]string{"Error": err})
		}
		h.mu.Unlock()
	}
}

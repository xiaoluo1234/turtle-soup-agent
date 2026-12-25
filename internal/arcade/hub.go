package arcade

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"github.com/gorilla/websocket"
	"math/big"
	rng "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Hub struct {
	mu       sync.Mutex
	rooms    map[string]*room
	password string
}

func New(password string) *Hub { return &Hub{rooms: map[string]*room{}, password: password} }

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
	Kind, Name, Code, Password, Text string
	Bid                              int
	Cards                            []int
	Stroke                           stroke
}
type state struct {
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
	people     []*player
	game, word string
	strokes    int
}

var words = strings.Fields("热气球 长颈鹿 摩天轮 向日葵 冰淇淋 机器人 仙人掌 直升机 大熊猫 自行车 斑马线 红绿灯 羽毛球 蛋糕 雨伞 鲸鱼 萝卜 闹钟 火箭 帽子 汉堡 西瓜 企鹅 雪人 灯塔 香蕉 眼镜 鲨鱼 月亮 水母 吉他 蜗牛 风筝 蝴蝶 猫头鹰 蒲公英 望远镜 过山车 救护车 甜甜圈")

func (r *room) log(s string) {
	r.Log = append(r.Log, s)
	if len(r.Log) > 10 {
		r.Log = r.Log[1:]
	}
}
func (r *room) reset() {
	r.state = state{Code: r.Code, Phase: "wait", Lord: -1, Round: r.Round}
	r.table = table{}
	r.word = ""
	r.strokes = 0
	for _, p := range r.people {
		r.Names = append(r.Names, p.name)
		r.Scores = append(r.Scores, p.score)
	}
}
func (r *room) start() {
	old := r.word
	r.reset()
	r.Round++
	if r.game == "draw" {
		r.Phase = "draw"
		r.Turn = (r.Round - 1) % len(r.people)
		for r.word == "" || r.word == old {
			r.word = words[rng.IntN(len(words))]
		}
		r.Letters = utf8.RuneCountInString(r.word)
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
	if a.Kind == "start" && i == 0 && (r.Phase == "wait" || r.Phase == "end") {
		if r.game == "draw" && len(r.people) < 2 {
			return "至少需要两人"
		}
		r.start()
		for _, q := range r.people {
			q.send(map[string]bool{"Clear": true})
		}
	} else if r.Phase == "draw" {
		if i == r.Turn {
			switch a.Kind {
			case "stroke":
				s := a.Stroke
				if r.strokes >= 1500 {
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
				r.strokes++
				for _, q := range r.people {
					q.send(map[string]stroke{"Stroke": s})
				}
				return ""
			case "clear":
				r.strokes = 0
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
				p.score += 2
				r.people[r.Turn].score++
				r.Scores[i] += 2
				r.Scores[r.Turn]++
				r.Result = p.name + " 猜对了！猜中 +2，画师 +1"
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
		if h.password != "" && subtle.ConstantTimeCompare([]byte(a.Password), []byte(h.password)) != 1 {
			return nil, "房主口令不正确"
		}
		code := rand.Text()
		if h.password == "" {
			for {
				n, err := rand.Int(rand.Reader, big.NewInt(900000))
				if err != nil {
					return nil, "建房失败"
				}
				code = big.NewInt(n.Int64() + 100000).String()
				if h.rooms[code] == nil {
					break
				}
			}
		}
		r = &room{game: game}
		r.Code = code
		h.rooms[code] = r
	} else {
		r = h.rooms[strings.TrimSpace(a.Code)]
		if r == nil || r.game != game {
			return nil, "请核对游戏和房间码"
		}
		if r.Phase != "wait" && r.Phase != "end" {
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
	r.reset()
	r.broadcast()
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
		if err := r.act(p, a); err != "" {
			p.send(map[string]string{"Error": err})
		}
		h.mu.Unlock()
	}
}

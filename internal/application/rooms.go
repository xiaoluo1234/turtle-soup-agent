package application

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"sync"
	"time"
	"turtle/internal/telemetry"
	"unicode/utf8"

	"turtle/internal/agent/intent"
	"turtle/internal/domain/game"
	"turtle/internal/domain/puzzle"
	"turtle/internal/domain/room"
)

type Command struct {
	Kind, Name, Code, Token, Text, Password, Invite, PuzzleID, Difficulty string
	Random                                                                bool
}
type Client struct {
	Out             chan []byte
	active          bool
	id, token, name string
	last            time.Time
	table           *table
}
type table struct {
	*room.Room
	clients  map[string]*Client
	puzzle   puzzle.Puzzle
	lastAI   time.Time
	invite   string
	seen     map[string]bool
	previous string
	names    map[string]string
}
type Access struct {
	Host, Password string
	DailyLimit     int
}
type Rooms struct {
	access  Access
	day     string
	used    int
	mu      sync.Mutex
	tables  map[string]*table
	service Service
	library *Library
	ctx     context.Context
}

func NewRooms(ctx context.Context, svc Service, bank []puzzle.Puzzle) *Rooms {
	lib, _ := OpenLibrary(ctx, bank, nil)
	return NewRestrictedRooms(ctx, svc, lib, Access{})
}
func NewRestrictedRooms(ctx context.Context, svc Service, lib *Library, access Access) *Rooms {
	h := &Rooms{access: access, tables: map[string]*table{}, service: svc, library: lib, ctx: ctx}
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				h.clean(now)
			}
		}
	}()
	return h
}
func (h *Rooms) clean(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for code, t := range h.tables {
		expired := t.Expire(now)
		if len(expired) > 0 {
			slog.Info("释放离线座位", "room", code, "count", len(expired), "remaining", len(t.clients)-len(expired))
		}
		for _, id := range expired {
			delete(t.clients, id)
		}
		if len(t.clients) == 0 {
			delete(h.tables, code)
		} else if len(expired) > 0 {
			t.broadcast()
		}
	}
}
func (c *Client) send(data []byte) {
	// Keep the latest full snapshot when a browser falls behind.
	select {
	case c.Out <- data:
	default:
		select {
		case <-c.Out:
		default:
		}
		c.Out <- data
	}
}
func (c *Client) fail(msg string) {
	slog.Warn("操作未接受", "room", c.table.Code, "player", c.id[:6], "reason", msg)
	b, _ := json.Marshal(map[string]string{"error": msg})
	c.send(b)
}
func (t *table) broadcast() {
	b, _ := json.Marshal(struct {
		State room.View `json:"state"`
	}{t.View})
	for _, c := range t.clients {
		if c.active {
			c.send(b)
		}
	}
}
func (h *Rooms) Connect(cmd Command) (*Client, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var t *table
	if cmd.Kind == "create" {
		if h.access.Password != "" && subtle.ConstantTimeCompare([]byte(cmd.Password), []byte(h.access.Password)) != 1 {
			return nil, errors.New("房主口令不正确")
		}
		if len(h.tables) >= 64 {
			return nil, errors.New("房间已满，稍后再试")
		}
		for {
			n, err := rand.Int(rand.Reader, big.NewInt(1000000))
			if err != nil {
				return nil, err
			}
			code := fmt.Sprintf("%06d", n)
			if h.tables[code] == nil {
				t = &table{Room: room.New(code), clients: map[string]*Client{}}
				break
			}
		}
	} else if cmd.Kind == "join" {
		t = h.tables[cmd.Code]
		if h.access.Password != "" && cmd.Token == "" && (t == nil || cmd.Invite == "" || cmd.Invite != t.invite) {
			return nil, errors.New("请使用房主分享的完整邀请链接")
		}
	}
	if t == nil {
		return nil, errors.New("房间不存在或已关闭")
	}
	c := &Client{active: true, table: t, Out: make(chan []byte, 8), name: strings.TrimSpace(cmd.Name)}
	if cmd.Token != "" {
		for _, old := range t.clients {
			if old.token == cmd.Token {
				if old.active {
					old.send([]byte(`{"replaced":true}`))
					close(old.Out)
					old.active = false
				}
				c.id, c.token, c.name, c.last = old.id, old.token, old.name, old.last
				t.SetOnline(c.id, true)
				break
			}
		}
		if c.id == "" {
			return nil, errors.New("座位已过期，请重新加入")
		}
	} else {
		id, err := t.Join(c.name)
		if err != nil {
			return nil, err
		}
		c.id = id
		c.token = rand.Text()
	}
	if h.access.Password != "" && t.invite == "" {
		t.invite = rand.Text()
	}
	h.tables[t.Code] = t
	t.clients[c.id] = c
	slog.Info("玩家进入", "room", t.Code, "player", c.id[:6], "action", cmd.Kind, "resume", cmd.Token != "", "seats", len(t.clients))
	hello, _ := json.Marshal(map[string]string{"id": c.id, "token": c.token, "code": t.Code, "invite": t.invite})
	c.send(hello)
	t.broadcast()
	return c, nil
}
func (h *Rooms) Disconnect(c *Client, leave bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := c.table
	if t.clients[c.id] != c {
		return
	}
	if c.active {
		close(c.Out)
		c.active = false
	}
	slog.Info("玩家离开", "room", t.Code, "player", c.id[:6], "voluntary", leave)
	if leave {
		t.Leave(c.id)
		delete(t.clients, c.id)
		if len(t.clients) == 0 {
			delete(h.tables, t.Code)
		}
	} else {
		t.SetOnline(c.id, false)
	}
	t.broadcast()
}

func (h *Rooms) Act(c *Client, cmd Command) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := c.table
	if t.clients[c.id] != c || !c.active {
		return
	}
	if time.Since(c.last) < 250*time.Millisecond {
		c.fail("操作太快，请稍等")
		return
	}
	c.last = time.Now()
	text := strings.TrimSpace(cmd.Text)
	if utf8.RuneCountInString(text) > 500 {
		c.fail("最多输入 500 字")
		return
	}
	if cmd.Kind == "chat" {
		if text != "" {
			c.send([]byte(`{"accepted":true}`))
			slog.Info("玩家讨论", "room", t.Code, "player", c.id[:6], "chars", utf8.RuneCountInString(text))
			t.Add("chat", c.name, text)
			t.broadcast()
		}
		return
	}
	if t.Busy != "" {
		c.fail("主持人正在判题，可以先讨论")
		return
	}
	if cmd.Kind == "start" {
		if c.id != t.Host || t.Phase == "playing" {
			c.fail("仅房主可在等待或结算时开局")
			return
		}
		if t.seen == nil {
			t.seen = map[string]bool{}
		}
		entry, ok := t.pick(h.library.Published(), cmd)
		if !ok {
			c.fail("没有符合条件的已发布题目，请重新选题")
			return
		}
		p := entry.Puzzle
		if err := t.Begin(c.id, p.Title, p.Surface, p.HintLimit); err != nil {
			c.fail(err.Error())
			return
		}
		t.previous = entry.ID
		t.seen[entry.ID] = true
		t.puzzle = p
		t.names = make(map[string]string)
		t.lastAI = time.Time{}
		text = "开局"
	} else {
		if t.Phase != "playing" {
			c.fail("请等待房主开局")
			return
		}
		switch cmd.Kind {
		case "ask":
			if kind, _ := intent.Parse(text); kind != intent.Ask {
				c.fail("请使用对应的操作按钮")
				return
			}
		case "solve":
			if text != "" {
				text = "我来还原 " + text
			}
		case "hint":
			text = "提示"
		default:
			return
		}
		if text == "" {
			return
		}
		if cmd.Kind != "hint" {
			if time.Since(t.lastAI) < 2*time.Second {
				c.fail("请稍等两秒再提问")
				return
			}
			if h.access.DailyLimit > 0 {
				day := time.Now().UTC().Format(time.DateOnly)
				if h.day != day {
					h.day = day
					h.used = 0
				}
				if h.used >= h.access.DailyLimit {
					c.fail("今日判题次数已用完")
					return
				}
				h.used++
			}
			t.lastAI = time.Now()
		}
		t.Add(cmd.Kind, c.name, strings.TrimSpace(cmd.Text))
	}
	c.send([]byte(`{"accepted":true}`))
	t.Busy = cmd.Kind
	t.broadcast()
	svc := h.service
	svc.Puzzle = t.puzzle
	msg := Message{Group: t.Group, ID: rand.Text(), User: c.id, Text: text, Mentioned: true}
	ctx := telemetry.With(h.ctx, slog.With("room", t.Code, "round", t.Round, "player", c.id[:6], "action", cmd.Kind))
	go h.evaluate(ctx, t, svc, msg, c.name)
}

// A single outstanding game action per room. Chat and other rooms stay responsive.
func (h *Rooms) evaluate(parent context.Context, t *table, svc Service, m Message, name string) {
	ctx, cancel := context.WithTimeout(parent, 75*time.Second)
	defer cancel()
	result := svc.Handle(ctx, m)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.tables[t.Code] != t {
		return
	}
	kind := t.Busy
	t.Busy = ""
	if result.Err != nil {
		if kind == "start" {
			t.Phase = "waiting"
			delete(t.seen, t.previous)
			t.Round--
			t.Title = ""
			t.Surface = ""
		}
		msg := "判题失败，请重试"
		switch {
		case result.Stage == "save" || result.Stage == "load":
			msg = "对局读写失败，请稍后重试"
		case ctx.Err() != nil || errors.Is(result.Err, context.DeadlineExceeded):
			msg = "AI 等待超时，本次未计数，请重试"
		case errors.Is(result.Err, game.ErrInvalid):
			msg = "AI 返回的判定格式有误，请重试"
		}
		t.Add("error", "主持人", msg+"。排查编号 "+result.RequestID)
	} else {
		t.Hints, t.Questions, t.Attempts = result.Hints, result.Questions, result.Attempts
		if kind != "start" {
			t.Add("answer", "主持人", result.Reply)
		}
		if kind == "ask" && result.Confirmed {
			t.Clues = append(t.Clues, room.Clue{Question: m.Text, Name: name})
		}
		if kind == "ask" || kind == "solve" {
			t.names[m.User] = name
		}
		if result.Won {
			for _, row := range result.Ranking {
				t.Ranking = append(t.Ranking, room.RankedPlayer{Standing: row, Name: t.names[row.ID]})
			}
			t.Phase = "finished"
			t.Winner = name
			t.Ended = time.Now().Unix()
		}
	}
	t.broadcast()
}

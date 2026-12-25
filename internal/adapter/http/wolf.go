package httpadapter

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
	"turtle/internal/domain/wolf"
)

type wolfRoom struct {
	game     wolf.Game
	tokens   map[string]int
	touched  time.Time
	lastChat map[int]time.Time
	seen     map[int]time.Time
}
type wolfRequest struct {
	Kind, Code, Name, Token, Password, Text string
	Turn, Target                            int
}
type wolfReply struct {
	Code, Token string
	State       wolf.View
}

func WolfRoutes(mux *http.ServeMux, password string) {
	var mu sync.Mutex
	rooms := map[string]*wolfRoom{}
	mux.HandleFunc("POST /api/wolf", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var c wolfRequest
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c) != nil {
			http.Error(w, "请求无效", 400)
			return
		}
		mu.Lock()
		locked := true
		defer func() {
			if locked {
				mu.Unlock()
			}
		}()
		now := time.Now()
		c.Name = strings.TrimSpace(c.Name)
		if c.Kind == "create" || c.Kind == "join" {
			if c.Name == "" || len([]rune(c.Name)) > 12 {
				http.Error(w, "昵称请填写 1 到 12 个字", 400)
				return
			}
		}
		if c.Kind == "create" {
			if password == "" || subtle.ConstantTimeCompare([]byte(c.Password), []byte(password)) != 1 {
				http.Error(w, "房主密码错误", 403)
				return
			}
			for k, v := range rooms {
				if now.Sub(v.touched) > 2*time.Hour {
					delete(rooms, k)
				}
			}
			if len(rooms) >= 500 {
				http.Error(w, "房间已满，请稍后再试", 429)
				return
			}
			for {
				c.Code = rand.Text()[:10]
				if rooms[c.Code] == nil {
					break
				}
			}
			rooms[c.Code] = &wolfRoom{game: wolf.Game{Phase: wolf.Lobby}, tokens: map[string]int{}, lastChat: map[int]time.Time{}, seen: map[int]time.Time{}, touched: now}
		}
		room := rooms[c.Code]
		if room == nil || now.Sub(room.touched) > 2*time.Hour {
			http.Error(w, "房间不存在或已过期", 404)
			return
		}
		g := &room.game
		id := room.tokens[c.Token]
		if c.Kind == "create" || c.Kind == "join" {
			id = g.Join(c.Name)
			if id == 0 {
				http.Error(w, "已开局、满员或昵称重复", 409)
				return
			}
			c.Token = rand.Text()
			room.tokens[c.Token] = id
		}
		if id == 0 {
			http.Error(w, "座位已失效，请重新加入", 401)
			return
		}
		room.touched = now
		room.seen[id] = now
		// A closed host tab must not block the lobby or the next game.
		if (g.Phase == wolf.Lobby || g.Phase == wolf.End) && now.Sub(room.seen[g.Host]) > 90*time.Second {
			g.Host = id
		}
		g.Advance(now)
		switch c.Kind {
		case "leave":
			delete(room.tokens, c.Token)
			delete(room.lastChat, id)
			delete(room.seen, id)
			g.Leave(id)
			if len(room.tokens) == 0 {
				delete(rooms, c.Code)
			}
			w.WriteHeader(204)
			return
		case "start":
			if c.Turn != g.Turn || !g.Start(id, now) {
				http.Error(w, "仅房主可在等待或结算时开局", 409)
				return
			}
		case "act", "chat":
			if c.Kind == "chat" && now.Sub(room.lastChat[id]) < time.Second {
				http.Error(w, "发言过快", 429)
				return
			}
			if !g.Act(id, c.Turn, c.Target, c.Text, c.Kind == "chat") {
				http.Error(w, "行动无效或阶段已结束", 409)
				return
			}
			if c.Kind == "chat" {
				room.lastChat[id] = now
			}
		case "create", "join", "sync":
		default:
			http.Error(w, "未知操作", 400)
			return
		}
		g.Advance(now)
		reply := wolfReply{c.Code, c.Token, g.View(id, now)}
		mu.Unlock()
		locked = false
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reply)
	})
}

package wolf

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

const (
	Wolf     = "狼人"
	Seer     = "预言家"
	Witch    = "女巫"
	Villager = "平民"
	Lobby    = "等待开局"
	Night    = "夜晚"
	Potion   = "用药"
	Day      = "白天"
	End      = "已结束"
)

type Seat struct {
	ID        int
	Name      string
	Bot, Dead bool
	Role      string
	choice    int
	acted     bool
	known     map[int]bool
}
type Message struct {
	From      int
	Text      string
	Private   bool
	recipient int
}
type Game struct {
	Seats             []*Seat
	Host, Round, Turn int
	Phase, Winner     string
	until             time.Time
	saved, poisoned   bool
	victim            int
	log               []Message
}
type View struct {
	Seats                          []Seat
	Me, Host, Round, Turn, Seconds int
	Phase, Winner, Action          string
	Targets                        []int
	Messages                       []Message
	Save                           int
}

func (g *Game) say(to, from int, text string) {
	g.log = append(g.log, Message{from, text, to != 0, to})
	if len(g.log) > 160 {
		g.log = g.log[1:]
	}
}

func (g *Game) Join(name string) int {
	if g.Phase != Lobby || len(g.Seats) >= 7 {
		return 0
	}
	id := 1
	for _, s := range g.Seats {
		if s.Name == name {
			return 0
		}
		if s.ID == id {
			id++
		}
	}
	if len(g.Seats) == 0 {
		g.Host = id
	}
	g.Seats = slices.Insert(g.Seats, id-1, &Seat{ID: id, Name: name})
	return id
}

func (g *Game) Leave(id int) {
	for i, s := range g.Seats {
		if s.ID == id {
			if g.Phase == Lobby || g.Phase == End {
				g.Seats = slices.Delete(g.Seats, i, i+1)
			} else {
				s.Bot = true
			}
			break
		}
	}
	if id == g.Host {
		for _, s := range g.Seats {
			if !s.Bot {
				g.Host = s.ID
				break
			}
		}
	}
}

func (g *Game) Start(id int, now time.Time) bool {
	if id != g.Host || (g.Phase != Lobby && g.Phase != End) {
		return false
	}
	next := Game{Phase: Lobby, Turn: g.Turn}
	for _, s := range g.Seats {
		if !s.Bot {
			next.Seats = append(next.Seats, &Seat{ID: s.ID, Name: s.Name})
		}
	}
	for i := 1; i <= 7; i++ {
		if i > len(next.Seats) || next.Seats[i-1].ID != i {
			next.Seats = slices.Insert(next.Seats, i-1, &Seat{ID: i, Name: []string{"松子", "北辰", "阿南", "小满", "青禾", "星野", "芥末"}[i-1], Bot: true})
		}
	}
	next.Host = id
	*g = next
	deck := []string{Wolf, Wolf, Seer, Witch, Villager, Villager, Villager}
	rand.Shuffle(7, func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	for i, s := range g.Seats {
		s.Role = deck[i]
		s.known = map[int]bool{}
	}
	g.enter(Night, now)
	return true
}

func (g *Game) enter(phase string, now time.Time) {
	g.Phase = phase
	g.Turn++
	g.until = now.Add(45 * time.Second)
	for _, s := range g.Seats {
		s.acted = false
		s.choice = 0
	}
	if phase == Night {
		g.Round++
		g.say(0, 0, fmt.Sprintf("第 %d 夜 · 天黑请闭眼", g.Round))
	}
	if phase == Day {
		g.until = now.Add(150 * time.Second)
	}
}

func (g *Game) options(s *Seat) (string, []int) {
	if s.Dead || s.acted {
		return "", nil
	}
	action := ""
	switch g.Phase {
	case Night:
		if s.Role == Wolf {
			action = "袭击"
		}
		if s.Role == Seer {
			action = "查验"
		}
	case Potion:
		if s.Role == Witch && (!g.saved || !g.poisoned) {
			action = "用药"
		}
	case Day:
		action = "投票"
	}
	if action == "" {
		return "", nil
	}
	var ids []int
	for _, p := range g.Seats {
		if p.Dead || p == s || action == "袭击" && p.Role == Wolf || action == "用药" && g.poisoned {
			continue
		}
		ids = append(ids, p.ID)
	}
	if action == "用药" && !g.saved {
		ids = append(ids, -1)
	}
	if action == "用药" || action == "投票" {
		ids = append(ids, 0)
	}
	return action, ids
}

func (g *Game) View(id int, now time.Time) View {
	v := View{Me: id, Host: g.Host, Round: g.Round, Phase: g.Phase, Winner: g.Winner, Turn: g.Turn, Seconds: max(0, int(g.until.Sub(now).Seconds()+0.99))}
	if v.Phase == Potion {
		v.Phase = Night
	}
	for _, s := range g.Seats {
		p := *s
		if p.ID == id {
			v.Action, v.Targets = g.options(s)
			if v.Action == "用药" && !g.saved {
				v.Save = g.victim
			}
		} else if g.Phase != End && !(s.Role == Wolf && g.Seats[id-1].Role == Wolf) {
			p.Role = ""
		}
		v.Seats = append(v.Seats, p)
	}
	for _, m := range g.log {
		if m.recipient == 0 || m.recipient == id {
			v.Messages = append(v.Messages, m)
		}
	}
	return v
}

func (g *Game) Act(id, turn, target int, text string, chat bool) bool {
	if turn != g.Turn || g.Phase == Lobby || g.Phase == End {
		return false
	}
	s := g.Seats[id-1]
	if s.Dead || s.Bot {
		return false
	}
	if chat {
		text = strings.TrimSpace(text)
		if text == "" || len([]rune(text)) > 180 {
			return false
		}
		if g.Phase == Day {
			g.say(0, id, text)
			return true
		}
		if g.Phase == Night && s.Role == Wolf {
			for _, p := range g.Seats {
				if p.Role == Wolf {
					g.say(p.ID, id, text)
				}
			}
			return true
		}
		return false
	}
	_, ids := g.options(s)
	if !slices.Contains(ids, target) {
		return false
	}
	s.choice = target
	s.acted = true
	return true
}

func pick(ids []int) int { return ids[rand.IntN(len(ids))] }

func (g *Game) auto(s *Seat, action string, ids []int) int {
	switch action {
	case "用药":
		if !g.saved && (s.ID == g.victim || rand.IntN(2) == 0) {
			return -1
		}
		if !g.poisoned && g.Round > 1 && rand.IntN(3) == 0 {
			return pick(slices.DeleteFunc(ids, func(id int) bool { return id <= 0 }))
		}
		return 0
	case "投票":
		ids = ids[:len(ids)-1]
		for _, id := range ids {
			if s.known[id] {
				return id
			}
		}
		if s.Role == Wolf {
			ids = slices.DeleteFunc(ids, func(id int) bool { return g.Seats[id-1].Role == Wolf })
		}
	case "查验":
		for _, id := range ids {
			if _, ok := s.known[id]; !ok {
				return id
			}
		}
	}
	return pick(ids)
}

// Advance resolves automatic actions until a live player must decide or the game ends.

func (g *Game) Advance(now time.Time) {
	for g.Phase != Lobby && g.Phase != End {
		for _, s := range g.Seats {
			action, ids := g.options(s)
			if action == "" {
				continue
			}
			if !s.Bot && now.Before(g.until) {
				return
			}
			s.acted = true
			if s.Bot || g.Phase == Night {
				s.choice = g.auto(s, action, ids)
			}
		}
		switch g.Phase {
		case Night:
			g.resolveAttacks(now)
		case Potion:
			g.resolvePotions(now)
		case Day:
			g.resolveVotes(now)
		}
	}
}

func (g *Game) finish() bool {
	wolves, good := 0, 0
	for _, s := range g.Seats {
		if !s.Dead {
			if s.Role == Wolf {
				wolves++
			} else {
				good++
			}
		}
	}
	if wolves > 0 && wolves < good {
		return false
	}
	g.Winner = "好人"
	if wolves > 0 {
		g.Winner = Wolf
	}
	g.Phase = End
	g.Turn++
	g.say(0, 0, g.Winner+"阵营获胜 · 全员身份已揭晓")
	return true
}

func (g *Game) resolveAttacks(now time.Time) {
	var attacks, human []int
	for _, s := range g.Seats {
		if s.Dead {
			continue
		}
		if s.Role == Wolf {
			attacks = append(attacks, s.choice)
			if !s.Bot {
				human = append(human, s.choice)
			}
		}
		if s.Role == Seer {
			wolf := g.Seats[s.choice-1].Role == Wolf
			s.known[s.choice] = wolf
			result := "好人"
			if wolf {
				result = Wolf
			}
			g.say(s.ID, 0, fmt.Sprintf("查验结果 · %d 号是%s", s.choice, result))
		}
	}
	if len(human) > 0 {
		attacks = human
	}
	g.victim = pick(attacks)
	g.enter(Potion, now)
}

func (g *Game) resolvePotions(now time.Time) {
	poison := 0
	for _, s := range g.Seats {
		if s.choice == -1 {
			g.saved = true
			g.victim = 0
		}
		if s.choice > 0 {
			g.poisoned = true
			poison = s.choice
		}
	}
	deaths := []string{}
	for _, s := range g.Seats {
		if s.ID == g.victim || s.ID == poison {
			s.Dead = true
			deaths = append(deaths, fmt.Sprintf("%d 号", s.ID))
		}
	}
	report := "昨夜平安"
	if len(deaths) > 0 {
		report = strings.Join(deaths, "、") + " 出局"
	}
	g.say(0, 0, fmt.Sprintf("第 %d 天 · %s", g.Round, report))
	if g.finish() {
		return
	}
	g.enter(Day, now)
	for _, s := range g.Seats {
		if s.Bot && !s.Dead {
			_, ids := g.options(s)
			s.choice = g.auto(s, "投票", ids)
			s.acted = true
			line := fmt.Sprintf("我暂时怀疑 %d 号，听听大家怎么说。", s.choice)
			if s.Role == Seer {
				line = "我是预言家。"
				for id, bad := range s.known {
					result := "好人"
					if bad {
						result = Wolf
					}
					line += fmt.Sprintf("%d 号是%s。", id, result)
				}
			} else if s.Role == Wolf && rand.IntN(3) == 0 {
				line = fmt.Sprintf("我才是预言家，%d 号是狼人。", s.choice)
			} else if s.ID%2 == 0 {
				line = fmt.Sprintf("这轮我投 %d 号，有人能保他吗？", s.choice)
			}
			g.say(0, s.ID, line)
		}
	}
}

func (g *Game) resolveVotes(now time.Time) {
	var counts [8]int
	var votes []string
	for _, s := range g.Seats {
		if s.Dead {
			continue
		}
		vote := "弃"
		if s.choice > 0 {
			counts[s.choice]++
			vote = fmt.Sprint(s.choice)
		}
		votes = append(votes, fmt.Sprintf("%d→%s", s.ID, vote))
	}
	g.say(0, 0, "票型 · "+strings.Join(votes, "　"))
	best, out := 0, 0
	for id, n := range counts {
		if n > best {
			best = n
			out = id
		} else if best == n {
			out = 0
		}
	}
	if out == 0 {
		g.say(0, 0, "平票或全员弃票，无人出局")
	} else {
		g.Seats[out-1].Dead = true
		g.say(0, 0, fmt.Sprintf("%d 号被投票放逐", out))
	}
	if g.finish() {
		return
	}
	g.enter(Night, now)
}

// Package room owns the public multiplayer state, separate from the secret puzzle snapshot.
package room

import (
	"crypto/rand"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"turtle/internal/domain/game"
)

const MaxPlayers = 8

type Player struct {
	ID, Name string
	Online   bool
}
type Event struct {
	Kind, Name, Text string
	At               int64
}
type Clue struct {
	Question, Name string
}
type RankedPlayer struct {
	game.Standing
	Name string
}
type View struct {
	Ranking                                         []RankedPlayer `json:",omitempty"`
	Clues                                           []Clue
	Code, Host, Phase, Title, Surface, Busy, Winner string
	Players                                         []Player
	Events                                          []Event
	Hints, Limit, Questions, Attempts, Round        int
	Started, Ended                                  int64
}
type Room struct {
	View
	Group   string
	offline map[string]time.Time
}

func New(code string) *Room {
	return &Room{View: View{Code: code, Phase: "waiting", Events: []Event{}}, offline: map[string]time.Time{}}
}
func (r *Room) Join(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 12 || strings.ContainsAny(name, "\r\n\t") {
		return "", errors.New("昵称需要 1 到 12 个字")
	}
	if len(r.Players) >= MaxPlayers {
		return "", errors.New("房间已满")
	}
	for _, p := range r.Players {
		if p.Name == name {
			return "", errors.New("昵称已有人使用，请换一个")
		}
	}
	id := rand.Text()
	r.Players = append(r.Players, Player{id, name, true})
	if r.Host == "" {
		r.Host = id
	}
	return id, nil
}
func (r *Room) SetOnline(id string, on bool) {
	for i, p := range r.Players {
		if p.ID == id {
			r.Players[i].Online = on
		}
	}
	if on {
		delete(r.offline, id)
	} else {
		r.offline[id] = time.Now()
	}
}
func (r *Room) Leave(id string) {
	for i, p := range r.Players {
		if p.ID == id {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			break
		}
	}
	delete(r.offline, id)
	if id == r.Host {
		r.Host = ""
		for _, p := range r.Players {
			if r.Host == "" || p.Online {
				r.Host = p.ID
			}
			if p.Online {
				break
			}
		}
	}
}
func (r *Room) Expire(now time.Time) []string {
	var ids []string
	for id, since := range r.offline {
		if now.Sub(since) > 90*time.Second {
			r.Leave(id)
			ids = append(ids, id)
		}
	}
	return ids
}
func (r *Room) Add(kind, name, text string) {
	r.Events = append(r.Events, Event{kind, name, text, time.Now().Unix()})
	if len(r.Events) > 100 {
		r.Events = r.Events[1:]
	}
}
func (r *Room) Begin(id, title, surface string, limit int) error {
	if id != r.Host || r.Phase == "playing" || r.Busy != "" {
		return errors.New("仅房主可在等待或结算时开局")
	}
	r.Group = "web:" + rand.Text()
	r.View = View{Code: r.Code, Host: r.Host, Players: r.Players, Phase: "playing", Title: title, Surface: surface, Limit: limit, Round: r.Round + 1, Started: time.Now().Unix(), Clues: []Clue{}, Events: []Event{}}
	return nil
}

package application

import (
	"context"
	"strings"
	"turtle/internal/domain/game"
)

type Message struct {
	ID, Group, User, Text string
	Mentioned             bool
}

type Result struct {
	Hints, Questions, Attempts int  `json:"-"`
	Won                        bool `json:"-"`
	Reply                      string
	Duplicate                  bool
	Err                        error `json:"-"`
}

func (a Service) Handle(ctx context.Context, m Message) Result {
	if !m.Mentioned {
		return Result{}
	}
	m.Text = strings.TrimSpace(m.Text)
	if m.ID == "" || m.Group == "" || m.User == "" || m.Text == "" || len(m.Text) > 4096 {
		return Result{Err: game.ErrInvalid}
	}
	if err := ctx.Err(); err != nil {
		return Result{Err: err}
	}
	key := game.MessageKey{Group: m.Group, ID: m.ID}
	session, dup, err := a.Repo.Load(ctx, key)
	if err != nil || dup {
		return Result{Duplicate: dup, Err: err}
	}
	reply, err := a.play(ctx, &session, m)
	if err != nil {
		return Result{Err: err}
	}
	if err = a.Repo.Save(ctx, key, session, reply); err != nil {
		return Result{Err: err}
	}
	return Result{Reply: reply, Hints: len(session.Used), Questions: len(session.History), Attempts: session.Attempts, Won: !session.Playing && session.Attempts > 0}
}

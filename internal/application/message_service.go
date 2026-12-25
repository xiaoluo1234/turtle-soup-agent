package application

import (
	"context"
	"strings"
	"time"
	"turtle/internal/domain/game"
	"turtle/internal/telemetry"
	"unicode/utf8"
)

type Message struct {
	ID, Group, User, Text string
	Mentioned             bool
}

type Result struct {
	Ranking                    []game.Standing `json:"-"`
	Hints, Questions, Attempts int             `json:"-"`
	Confirmed                  bool            `json:"-"`
	Won                        bool            `json:"-"`
	RequestID                  string          `json:"-"`
	Stage                      string          `json:"-"`
	Reply                      string
	Duplicate                  bool
	Err                        error `json:"-"`
}

func (a Service) Handle(ctx context.Context, m Message) (result Result) {
	ctx, id := telemetry.Request(ctx)
	start := time.Now()
	stage := "validate"
	defer func() {
		result.RequestID = id
		result.Stage = stage
		telemetry.Stage(ctx, "请求结束", start, result.Err, "stage", stage, "duplicate", result.Duplicate, "questions", result.Questions, "hints", result.Hints, "attempts", result.Attempts, "won", result.Won)
	}()
	telemetry.Log(ctx).Info("收到操作", "chars", utf8.RuneCountInString(m.Text), "mentioned", m.Mentioned)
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
	stage = "load"
	at := time.Now()
	session, dup, err := a.Repo.Load(ctx, key)
	telemetry.Stage(ctx, "读取对局", at, err, "duplicate", dup)
	if err != nil || dup {
		return Result{Duplicate: dup, Err: err}
	}
	stage = "play"
	at = time.Now()
	reply, confirmed, err := a.play(ctx, &session, m)
	telemetry.Stage(ctx, "执行游戏规则", at, err)
	if err != nil {
		return Result{Err: err}
	}
	stage = "save"
	at = time.Now()
	err = a.Repo.Save(ctx, key, session, reply)
	telemetry.Stage(ctx, "保存对局", at, err)
	if err != nil {
		return Result{Err: err}
	}
	return Result{Ranking: session.Ranking(), Reply: reply, Confirmed: confirmed, Hints: len(session.Used), Questions: len(session.History), Attempts: session.Attempts, Won: !session.Playing && session.Attempts > 0}
}

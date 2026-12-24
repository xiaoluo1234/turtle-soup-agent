// Package telemetry keeps raw messages, model inputs and credentials out of logs.
package telemetry

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"time"
	"turtle/internal/domain/game"
)

type key struct{}

func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, key{}, l)
}
func Log(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(key{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
func Request(ctx context.Context) (context.Context, string) {
	id := rand.Text()[:10]
	return With(ctx, Log(ctx).With("request", id)), id
}
func Reason(err error) string {
	var exit *exec.ExitError
	var sql interface{ SQLState() string }
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, game.ErrInvalid):
		return "invalid_decision"
	case errors.As(err, &exit):
		return fmt.Sprintf("exit_%d", exit.ExitCode())
	case errors.As(err, &sql):
		return "sql_" + sql.SQLState()
	default:
		return fmt.Sprintf("%T", err)
	}
}
func Stage(ctx context.Context, stage string, start time.Time, err error, fields ...any) {
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
	}
	Log(ctx).Log(ctx, level, stage, append([]any{"elapsed_ms", time.Since(start).Milliseconds(), "result", Reason(err)}, fields...)...)
}

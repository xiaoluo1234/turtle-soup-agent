package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"turtle/internal/adapter/http"
	"turtle/internal/adapter/websocket"
	"turtle/internal/agent"
	"turtle/internal/application"
	"turtle/internal/config"
	"turtle/internal/domain/puzzle"
	"turtle/internal/telemetry"
)

func webHandler(ctx context.Context, svc application.Service, c config.Config, model agent.Model, store application.LibraryStore) (http.Handler, error) {
	var seeds []puzzle.Puzzle
	for _, file := range []string{"puzzles/lighthouse.json", "puzzles/portrait.json", "puzzles/bell.json"} {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var p puzzle.Puzzle
		if json.Unmarshal(data, &p) != nil || p.Validate() != nil {
			return nil, puzzle.ErrInvalid
		}
		seeds = append(seeds, p)
	}
	initCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	lib, err := application.OpenLibrary(initCtx, seeds, store)
	if err != nil {
		slog.Error("题库初始化失败", "result", telemetry.Reason(err))
		return nil, errors.New("请核对题库数据库连接")
	}
	slog.Info("题库就绪", "persistent", lib.Persistent(), "count", len(lib.Snapshot().Items))
	rooms := application.NewRooms(ctx, svc, lib, application.Access{Password: c.HostPassword, DailyLimit: 200})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	httpadapter.WolfRoutes(mux, c.HostPassword)
	httpadapter.LibraryRoutes(mux, lib, model, c.AdminPassword)
	mux.Handle("/", websocket.Handler(rooms, c.Host, c.HostPassword, model))
	return mux, nil
}

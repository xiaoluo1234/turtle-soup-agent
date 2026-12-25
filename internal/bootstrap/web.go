package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"time"
	"turtle/internal/telemetry"

	"turtle/internal/adapter/http"
	"turtle/internal/adapter/websocket"
	"turtle/internal/agent"
	"turtle/internal/application"
	"turtle/internal/domain/puzzle"
)

func webHandler(ctx context.Context, svc application.Service, access application.Access, model agent.Model, store application.LibraryStore) (http.Handler, error) {
	bank := []puzzle.Puzzle{svc.Puzzle}
	for _, file := range []string{"puzzles/portrait.json", "puzzles/bell.json"} {
		data, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var p puzzle.Puzzle
		if json.Unmarshal(data, &p) != nil || p.Validate() != nil {
			return nil, puzzle.ErrInvalid
		}
		bank = append(bank, p)
	}
	initCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	lib, err := application.OpenLibrary(initCtx, bank, store)
	if err != nil {
		var dns *net.DNSError
		var ne net.Error
		log.Printf("题库初始化失败 result=%s dns=%t network=%t", telemetry.Reason(err), errors.As(err, &dns), errors.As(err, &ne))
		return nil, errors.New("题库初始化失败，请核对数据库连接")
	}
	log.Printf("题库就绪 persistent=%t count=%d", lib.Persistent(), len(lib.Snapshot().Items))
	game := websocket.Handler(application.NewRestrictedRooms(ctx, svc, lib, access), access.Host, access.Password)
	handler := http.NewServeMux()
	handler.Handle("/", game)
	password := os.Getenv("SOUP_ADMIN_PASSWORD")
	if password == access.Password {
		password = ""
	}
	httpadapter.WolfRoutes(handler, access.Password)
	httpadapter.LibraryRoutes(handler, lib, model, password)
	// Optional listener shares rooms but never exposes /message or the bridge token.
	if addr := os.Getenv("SOUP_WEB_LISTEN"); addr != "" && access.Host == "" {
		lan := http.NewServeMux()
		lan.Handle("GET /api/puzzles", handler)
		lan.Handle("POST /api/wolf", handler)
		lan.Handle("/", game)
		srv := &http.Server{Addr: addr, Handler: lan, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second}
		go func() {
			if err := srv.ListenAndServe(); err != nil {
				log.Println("联机监听失败", err)
			}
		}()
	}
	return handler, nil
}

package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"turtle/internal/adapter/websocket"
	"turtle/internal/application"
	"turtle/internal/domain/puzzle"
)

func webHandler(ctx context.Context, svc application.Service, access application.Access) (http.Handler, error) {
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
	handler := websocket.Handler(application.NewRestrictedRooms(ctx, svc, bank, access), access.Host)
	// Optional listener shares rooms but never exposes /message or the bridge token.
	if addr := os.Getenv("SOUP_WEB_LISTEN"); addr != "" && access.Host == "" {
		srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second}
		go func() {
			if err := srv.ListenAndServe(); err != nil {
				log.Println("联机监听失败", err)
			}
		}()
	}
	return handler, nil
}

package websocket

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"turtle/internal/application"
	"turtle/internal/arcade"
)

func Handler(h *application.Rooms, publicHost, password string) http.Handler {
	games := arcade.New(password)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		allowed := strings.EqualFold(host, "localhost") || net.ParseIP(host) != nil
		if publicHost != "" {
			allowed = strings.EqualFold(r.Host, publicHost) && (strings.EqualFold(r.Header.Get("Origin"), "https://"+publicHost) || host == "127.0.0.1" && r.Header.Get("Origin") == "http://"+publicHost)
		}
		if !allowed || r.Header.Get("Origin") == "" {
			http.Error(w, "origin required", 403)
			return
		}
		up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetReadLimit(8192)
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		if game := r.URL.Query().Get("game"); game == "draw" || game == "cards" {
			games.Serve(conn, game, write)
			return
		}
		var cmd application.Command
		if conn.ReadJSON(&cmd) != nil {
			return
		}
		client, err := h.Connect(cmd)
		if err != nil {
			slog.Warn("加入房间失败", "cause", err.Error())
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			conn.WriteJSON(map[string]string{"error": err.Error()})
			return
		}
		leave := false
		defer func() { h.Disconnect(client, leave) }()
		go write(conn, client.Out)
		extend := func(string) error { return conn.SetReadDeadline(time.Now().Add(time.Minute)) }
		extend("")
		conn.SetPongHandler(extend)
		for {
			var action application.Command
			if err := conn.ReadJSON(&action); err != nil {
				if !websocket.IsCloseError(err, 1000, 1001) {
					slog.Warn("WebSocket 断开", "type", fmt.Sprintf("%T", err))
				}
				return
			}
			if action.Kind == "leave" {
				leave = true
				return
			}
			h.Act(client, action)
		}
	})
	mux.HandleFunc("GET /room/{code}", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "web/dist/index.html") })
	mux.Handle("GET /", http.FileServer(http.Dir("web/dist")))
	return mux
}
func write(conn *websocket.Conn, out <-chan []byte) {
	defer conn.Close()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case msg, ok := <-out:
			if !ok {
				return
			}
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if conn.WriteMessage(websocket.TextMessage, msg) != nil {
				return
			}
		case <-ticker.C:
			if conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)) != nil {
				return
			}
		}
	}
}

package bootstrap

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
	"turtle/internal/application"
)

// Run only the browser game. The private chat bridge is never mounted here.
func cloudServer(web http.Handler) error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("GET /message", http.NotFound)
	mux.Handle("/", web)
	srv := http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, WriteTimeout: 15 * time.Second}
	return srv.ListenAndServe()
}

func cloudAccess() (application.Access, error) {
	host := strings.TrimSpace(os.Getenv("RENDER_EXTERNAL_HOSTNAME"))
	password := os.Getenv("SOUP_HOST_PASSWORD")
	if host == "" || len(strings.TrimSpace(password)) < 12 {
		return application.Access{}, errors.New("请配置 RENDER_EXTERNAL_HOSTNAME 和至少 12 位的 SOUP_HOST_PASSWORD")
	}
	return application.Access{Host: host, Password: password, DailyLimit: 200}, nil
}

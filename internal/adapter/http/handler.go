package httpadapter

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"time"

	"turtle/internal/application"
)

type Handler struct {
	token  string
	handle func(context.Context, application.Message) application.Result
}

func New(token string, handle func(context.Context, application.Message) application.Result) *Handler {
	return &Handler{token, handle}
}

func (a *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" && r.URL.Path == "/healthz" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "POST" || r.URL.Path != "/message" {
		http.NotFound(w, r)
		return
	}
	if a.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.token)) != 1 {
		w.WriteHeader(401)
		return
	}
	var m application.Message
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&m) != nil {
		w.WriteHeader(400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	result := a.handle(ctx, m)
	if result.Err != nil {
		http.Error(w, "处理失败，请稍后重试", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

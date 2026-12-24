package httpadapter

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
	"turtle/internal/agent"
	"turtle/internal/agent/analyzer"
	"turtle/internal/application"
	"turtle/internal/domain/puzzle"
	"turtle/internal/telemetry"
)

func LibraryRoutes(mux *http.ServeMux, lib *application.Library, model agent.Model, password string) {
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		http.ServeFile(w, r, "web/dist/index.html")
	})
	mux.HandleFunc("GET /api/puzzles", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		result := []puzzle.Summary{}
		for _, entry := range lib.Published() {
			result = append(result, entry.Summary())
		}
		json.NewEncoder(w).Encode(result)
	})
	slots := make(chan struct{}, 1)
	admin := http.NewServeMux()
	list := func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(struct {
			application.Catalog
			Persistent bool
		}{lib.Snapshot(), lib.Persistent()})
	}
	admin.HandleFunc("GET /api/admin/puzzles", list)
	admin.HandleFunc("POST /api/admin/puzzles", func(w http.ResponseWriter, r *http.Request) {
		var op application.Edit
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20)).Decode(&op) != nil {
			http.Error(w, "请检查题目格式或文件大小", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		if err := lib.Apply(ctx, op); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		list(w, r)
	})
	admin.HandleFunc("POST /api/admin/analyze", func(w http.ResponseWriter, r *http.Request) {
		var e puzzle.Entry
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&e) != nil {
			http.Error(w, "请检查题目格式", 400)
			return
		}
		e.Published = false
		if err := e.Check(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "正在分析其他题目，请稍后重试", 429)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		ctx, _ = telemetry.Request(ctx)
		at := time.Now()
		draft, err := analyzer.Analyze(ctx, model, puzzle.Puzzle{Title: e.Title, Surface: e.Surface, Solution: e.Solution})
		telemetry.Stage(ctx, "题目分析", at, err)
		if err != nil {
			http.Error(w, "分析未通过校验或模型暂时不可用，请重试或手动填写", 502)
			return
		}
		e.Puzzle = draft
		json.NewEncoder(w).Encode(e)
	})
	mux.Handle("/api/admin/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if len(strings.TrimSpace(password)) < 12 {
			http.Error(w, "管理员入口未启用，请配置独立的 SOUP_ADMIN_PASSWORD", 503)
			return
		}
		header, err := url.PathUnescape(r.Header.Get("Authorization"))
		if err != nil || subtle.ConstantTimeCompare([]byte(header), []byte("Bearer "+password)) != 1 {
			http.Error(w, "管理员密码不正确", 401)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		admin.ServeHTTP(w, r)
	}))
}

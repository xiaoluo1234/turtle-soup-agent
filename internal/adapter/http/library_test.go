package httpadapter

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"turtle/internal/application"
	"turtle/internal/domain/puzzle"
)

func TestLibraryPrivacy(t *testing.T) {
	lib, _ := application.OpenLibrary(t.Context(), []puzzle.Puzzle{{Title: "谜题", Surface: "秘密汤面", Solution: "秘密汤底"}}, nil)
	draft := puzzle.Entry{Puzzle: puzzle.Puzzle{Title: "秘密草稿", Surface: "问题", Solution: "秘密答案"}}
	if err := lib.Apply(t.Context(), application.Edit{Items: []puzzle.Entry{draft}}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	const admin = "test-only-admin"
	LibraryRoutes(mux, lib, nil, admin)
	get := func(path, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	const path = "/api/admin/puzzles"
	for _, key := range []string{"", "wrong"} {
		if w := get(path, key); w.Code != 401 || strings.Contains(w.Body.String(), "秘密") {
			t.Fatal("private data accessible")
		}
	}
	w := get("/api/puzzles", "")
	var summaries []map[string]any
	if w.Code != 200 || strings.Contains(w.Body.String(), "秘密") || json.Unmarshal(w.Body.Bytes(), &summaries) != nil || len(summaries) != 1 || len(summaries[0]) != 4 {
		t.Fatal("public summary must contain only published metadata")
	}
	if w = get(path, admin); w.Code != 200 || !strings.Contains(w.Body.String(), "秘密草稿") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("admin response invalid")
	}
	mux = http.NewServeMux()
	LibraryRoutes(mux, lib, nil, "")
	if w = get(path, ""); w.Code != 503 {
		t.Fatal("admin enabled without a password")
	}
}

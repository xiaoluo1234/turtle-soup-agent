package httpadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"turtle/internal/domain/wolf"
)

func TestWolfSevenClients(t *testing.T) {
	mux := http.NewServeMux()
	WolfRoutes(mux, "test-secret")
	request := func(c wolfRequest, status int) wolfReply {
		t.Helper()
		data, _ := json.Marshal(c)
		req := httptest.NewRequest("POST", "/api/wolf", bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s: got %d, want %d", c.Kind, w.Code, status)
		}
		var reply wolfReply
		if status == 200 && json.Unmarshal(w.Body.Bytes(), &reply) != nil {
			t.Fatal("invalid response")
		}
		return reply
	}
	request(wolfRequest{Kind: "create", Name: "host"}, 403)
	host := request(wolfRequest{Kind: "create", Name: "host", Password: "test-secret"}, 200)
	tokens := []string{host.Token}
	for i := 2; i <= 7; i++ {
		guest := request(wolfRequest{Kind: "join", Code: host.Code, Name: fmt.Sprint(i)}, 200)
		tokens = append(tokens, guest.Token)
	}
	request(wolfRequest{Kind: "join", Code: host.Code, Name: "extra"}, 409)
	request(wolfRequest{Kind: "sync", Code: host.Code, Token: "invalid"}, 401)
	request(wolfRequest{Kind: "start", Code: host.Code, Token: tokens[1]}, 409)
	request(wolfRequest{Kind: "start", Code: host.Code, Token: host.Token}, 200)
	for i, token := range tokens {
		v := request(wolfRequest{Kind: "sync", Code: host.Code, Token: token}, 200).State
		if v.Me != i+1 || len(v.Seats) != 7 || v.Seats[i].Role == "" {
			t.Fatal("missing seat")
		}
		for j, s := range v.Seats {
			if s.Bot || i != j && s.Role != "" && !(s.Role == wolf.Wolf && v.Seats[i].Role == wolf.Wolf) {
				t.Fatal("unexpected role")
			}
		}
	}
	for range 40 {
		for _, token := range tokens {
			c := wolfRequest{Kind: "sync", Code: host.Code, Token: token}
			v := request(c, 200).State
			if v.Winner != "" {
				return
			}
			if v.Action != "" {
				c.Kind = "act"
				c.Turn = v.Turn
				c.Target = v.Targets[len(v.Targets)-1]
				request(c, 200)
				request(c, 409)
			}
		}
	}
	t.Fatal("game did not end")
}

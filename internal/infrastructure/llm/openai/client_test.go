package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"turtle/internal/agent"
)

func TestChatOptions(t *testing.T) {
	for _, disable := range []bool{false, true} {
		t.Run(fmt.Sprint(disable), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/chat/completions" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test" {
					t.Error("bad chat request")
				}
				var body struct {
					Thinking *struct{ Type string }
					Format   struct{ Type string } `json:"response_format"`
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Format.Type != "json_object" {
					t.Error("expected JSON output")
				}
				if disable && (body.Thinking == nil || body.Thinking.Type != "disabled") || !disable && body.Thinking != nil {
					t.Error("wrong thinking option")
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"ok\":true}"}}]}`)
			}))
			defer server.Close()
			client := Client{Base: server.URL, Name: "test", Key: "test", DisableThinking: disable}
			got, err := client.Generate(context.Background(), agent.Request{Input: json.RawMessage("{}")})
			if err != nil || string(got) != `{"ok":true}` {
				t.Fatal(err)
			}
		})
	}
}

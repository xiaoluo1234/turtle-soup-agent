package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"turtle/internal/telemetry"

	"turtle/internal/agent"
	"turtle/internal/domain/game"
)

type Client struct{ Base, Name, Key string }

func (m Client) Generate(ctx context.Context, request agent.Request) (json.RawMessage, error) {
	u, e := url.Parse(m.Base)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !(u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) || m.Name == "" {
		return nil, errors.New("检查 LLM_BASE_URL 和 LLM_MODEL")
	}
	data, prompt := request.Input, request.Prompt
	body, _ := json.Marshal(map[string]any{"model": m.Name, "temperature": 0, "response_format": map[string]string{"type": "json_object"}, "messages": []map[string]string{{"role": "system", "content": prompt}, {"role": "user", "content": string(data)}}})
	req, e := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(m.Base, "/")+"/chat/completions", bytes.NewReader(body))
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", "application/json")
	if m.Key != "" {
		req.Header.Set("Authorization", "Bearer "+m.Key)
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	at := time.Now()
	resp, e := client.Do(req)
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	telemetry.Stage(ctx, "模型 HTTP 请求", at, e, "status", status)
	if e != nil {
		return nil, errors.New("模型连接失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New("模型 HTTP " + resp.Status)
	}
	var r struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r) != nil || len(r.Choices) == 0 {
		return nil, game.ErrInvalid
	}
	return json.RawMessage(r.Choices[0].Message.Content), nil
}

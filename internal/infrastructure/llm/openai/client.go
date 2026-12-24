package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
	"turtle/internal/telemetry"

	"turtle/internal/agent"
	"turtle/internal/domain/game"
)

type Client struct {
	Base, Name, Key string
	DisableThinking bool
}

func (m Client) Generate(ctx context.Context, request agent.Request) (json.RawMessage, error) {
	u, e := url.Parse(m.Base)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !(u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) || m.Name == "" {
		return nil, errors.New("检查 LLM_BASE_URL 和 LLM_MODEL")
	}
	data, prompt := request.Input, request.Prompt
	payload := map[string]any{"model": m.Name, "temperature": 0, "response_format": map[string]string{"type": "json_object"}, "messages": []map[string]string{{"role": "system", "content": prompt}, {"role": "user", "content": string(data)}}}
	if m.DisableThinking {
		payload["thinking"] = map[string]string{"type": "disabled"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, game.ErrInvalid
	}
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
	var resp *http.Response
	for attempt := 1; ; attempt++ {
		var connected atomic.Bool
		trace := &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { connected.Store(true) }}
		resp, e = client.Do(req.WithContext(httptrace.WithClientTrace(ctx, trace)))
		if e == nil || ctx.Err() != nil {
			break
		}
		var dns *net.DNSError
		var ne net.Error
		cause := "connect"
		switch {
		case errors.As(e, &dns):
			cause = "dns"
		case errors.Is(e, io.EOF):
			cause = "eof"
		case errors.As(e, &ne) && ne.Timeout():
			cause = "timeout"
		}
		// Only retry before a connection is acquired. Never replay a submitted billable request.
		retry := !connected.Load() && attempt < 3 && m.DisableThinking
		telemetry.Log(ctx).Warn("模型网络异常", "cause", cause, "attempt", attempt, "connected", connected.Load(), "retry", retry)
		if !retry {
			break
		}
		req.Body, _ = req.GetBody()
	}
	status := 0
	if resp != nil {
		status = resp.StatusCode
	}
	defer func() { telemetry.Stage(ctx, "模型 HTTP 请求", at, e, "status", status, "model", m.Name) }()
	if e != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("模型连接失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		e = errors.New("模型 HTTP " + http.StatusText(status))
		return nil, e
	}
	var r struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r) != nil || len(r.Choices) == 0 || !json.Valid([]byte(r.Choices[0].Message.Content)) {
		e = game.ErrInvalid
		return nil, game.ErrInvalid
	}
	return json.RawMessage(r.Choices[0].Message.Content), nil
}

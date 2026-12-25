package deepseek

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

	"turtle/internal/agent"
	"turtle/internal/domain/game"
	"turtle/internal/telemetry"
)

type Client struct {
	Base, Name, Key string
}

func (m Client) Generate(ctx context.Context, request agent.Request) (json.RawMessage, error) {
	u, e := url.Parse(m.Base)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || m.Name == "" {
		return nil, errors.New("DeepSeek 服务配置错误")
	}
	local := u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")
	if u.Scheme != "https" && !local {
		return nil, errors.New("DeepSeek 服务配置错误")
	}
	payload := map[string]any{
		"model":           m.Name,
		"temperature":     request.Temperature,
		"response_format": map[string]string{"type": "json_object"},
		"thinking":        map[string]string{"type": "disabled"},
		"messages": []map[string]string{
			{"role": "system", "content": request.Prompt},
			{"role": "user", "content": string(request.Input)},
		},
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
		retry := !connected.Load() && attempt < 3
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

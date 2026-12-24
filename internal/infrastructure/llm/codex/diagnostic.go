package codex

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Extract only known diagnostic categories. Never emit the CLI transcript.
type diagnostic struct {
	tail     string
	category string
}

func (d *diagnostic) Write(p []byte) (int, error) {
	text := d.tail + strings.ToLower(string(p))
rules:
	for _, rule := range []struct {
		category   string
		indicators []string
	}{
		{"auth", []string{"401 unauthorized", "refresh_token", "not logged in", "token has expired", "authentication failed"}},
		{"quota", []string{"429 too many", "rate limit", "usage limit", "quota exceeded"}},
		{"network", []string{"connection refused", "connection reset", "failed to connect", "request_timeout", "error sending request", "connection timed out", "proxy error", "dns error"}},
		{"model", []string{"model is not supported", "model_not_found", "invalid schema"}},
		{"permissions", []string{"permission denied", "read-only file system"}},
	} {
		for _, indicator := range rule.indicators {
			if strings.Contains(text, indicator) {
				d.category = rule.category
				break rules
			}

		}
	}
	d.tail = text[max(0, len(text)-80):]
	return len(p), nil
}

// Only inspect CLI error events, ignoring successful responses and tool output.
type eventDiagnostics struct {
	diagnostic
	line []byte
}

func (d *eventDiagnostics) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		part, rest, end := bytes.Cut(p, []byte{'\n'})
		p = rest
		d.line = append(d.line, part[:min(len(part), 65536-len(d.line))]...)
		if end {
			var event struct{ Type string }
			if json.Unmarshal(d.line, &event) == nil && (event.Type == "error" || event.Type == "turn.failed") {
				d.diagnostic.Write(d.line)
			}
			d.line = d.line[:0]
		}
	}
	return n, nil
}

package agent

import (
	"context"
	"encoding/json"
)

type Request struct {
	Temperature float64
	Prompt      string
	Input       json.RawMessage
}

type Model interface {
	Generate(context.Context, Request) (json.RawMessage, error)
}

func NewRequest(prompt string, body any) (Request, error) {
	raw, err := json.Marshal(body)
	return Request{Prompt: prompt, Input: raw}, err
}

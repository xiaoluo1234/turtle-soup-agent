package agent

import (
	"context"
	"encoding/json"
)

type Request struct {
	Prompt, Schema string
	Input          json.RawMessage
}

type Model interface {
	Generate(context.Context, Request) (json.RawMessage, error)
}

func NewRequest(prompt, schema string, body any) (Request, error) {
	raw, err := json.Marshal(body)
	return Request{Prompt: prompt, Schema: schema, Input: raw}, err
}

package memory

import (
	"context"
	"encoding/json"
	"sync"

	"turtle/internal/domain/game"
)

type Repository struct {
	mu    sync.RWMutex
	games map[string][]byte
	seen  map[game.MessageKey]bool
}

func New() *Repository {
	return &Repository{games: make(map[string][]byte), seen: make(map[game.MessageKey]bool)}
}

func (r *Repository) Load(ctx context.Context, k game.MessageKey) (game.Session, bool, error) {
	r.mu.RLock()
	data, dup := r.games[k.Group], r.seen[k]
	r.mu.RUnlock()
	var g game.Session
	if dup || len(data) == 0 {
		return g, dup, ctx.Err()
	}
	err := json.Unmarshal(data, &g)
	return g, false, err
}

func (r *Repository) Save(ctx context.Context, k game.MessageKey, s game.Session, _ string) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r.games[k.Group] = data
	r.seen[k] = true
	return nil
}

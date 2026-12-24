package game

import (
	"context"
)

type MessageKey struct{ Group, ID string }

// Load returns a detached snapshot. Save commits the snapshot and deduplication record together.
type Repository interface {
	Load(context.Context, MessageKey) (Session, bool, error)
	Save(context.Context, MessageKey, Session, string) error
}

package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib"

	"turtle/internal/domain/game"
	"turtle/migrations"
)

type Repository struct{ db *sql.DB }

func New(ctx context.Context, db *sql.DB) (*Repository, error) {
	if _, err := db.ExecContext(ctx, migrations.Initial); err != nil {
		return nil, err
	}
	return &Repository{db}, nil
}

func (s *Repository) Load(ctx context.Context, m game.MessageKey) (game.Session, bool, error) {
	var g game.Session
	var seen bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM soup_messages WHERE gid=$1 AND mid=$2)", m.Group, m.ID).Scan(&seen)
	if err != nil || seen {
		return g, seen, err
	}
	var raw []byte
	err = s.db.QueryRowContext(ctx, "SELECT state FROM soup_games WHERE gid=$1", m.Group).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return g, false, nil
	}
	if err != nil {
		return g, false, err
	}
	err = json.Unmarshal(raw, &g)
	return g, false, err
}

func (s *Repository) Save(ctx context.Context, m game.MessageKey, session game.Session, reply string) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO soup_messages VALUES($1,$2,$3)", m.Group, m.ID, reply); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO soup_games VALUES($1,$2) ON CONFLICT(gid) DO UPDATE SET state=excluded.state", m.Group, data); err != nil {
		return err
	}
	return tx.Commit()
}

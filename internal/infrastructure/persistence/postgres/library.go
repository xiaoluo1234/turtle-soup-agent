package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"turtle/internal/application"
	"turtle/migrations"
)

type LibraryStore struct{ DB *sql.DB }

func (s LibraryStore) OpenLibrary(ctx context.Context, seed application.Catalog) (application.Catalog, error) {
	if _, err := s.DB.ExecContext(ctx, migrations.Library); err != nil {
		return seed, err
	}
	raw, err := json.Marshal(seed.Items)
	if err != nil {
		return seed, err
	}
	if _, err = s.DB.ExecContext(ctx, "INSERT INTO soup_library(id,version,items) VALUES(1,0,$1) ON CONFLICT DO NOTHING", raw); err != nil {
		return seed, err
	}
	if err = s.DB.QueryRowContext(ctx, "SELECT version,items FROM soup_library WHERE id=1").Scan(&seed.Version, &raw); err != nil {
		return seed, err
	}
	seed.Items = nil
	err = json.Unmarshal(raw, &seed.Items)
	return seed, err
}
func (s LibraryStore) SaveLibrary(ctx context.Context, c application.Catalog) error {
	raw, err := json.Marshal(c.Items)
	if err != nil {
		return err
	}
	res, err := s.DB.ExecContext(ctx, "UPDATE soup_library SET version=$1,items=$2 WHERE id=1 AND version=$3", c.Version, raw, c.Version-1)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errors.New("library version conflict")
	}
	return nil
}

package migrations

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed demo/seed.sql
var demo string

func SeedDemo(ctx context.Context, db *sql.DB) error { _, err := db.ExecContext(ctx, demo); return err }

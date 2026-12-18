package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
)

//go:embed *.sql
var files embed.FS

// 题型字典随服务版本发布，在每次启动时按原 SQL 顺序同步。
const questionCatalog = "002_types.sql"

func Apply(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "select pg_advisory_xact_lock(73216031)"); err != nil { // 防并发
		return err
	}
	if _, err = tx.ExecContext(ctx, "create table if not exists schema_migrations(name text primary key)"); err != nil {
		return err
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var applied bool
		if err = tx.QueryRowContext(ctx, "select exists(select from schema_migrations where name=$1)", name).Scan(&applied); err != nil {
			return err
		}
		if applied && name != questionCatalog {
			continue
		}
		body, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if !applied {
			if _, err = tx.ExecContext(ctx, "insert into schema_migrations values ($1)", name); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

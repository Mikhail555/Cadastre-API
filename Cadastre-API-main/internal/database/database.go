package database

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"cadastre/internal/config"
)

//go:embed migrations/*.sql
var scripts embed.FS

func Open(ctx context.Context, c config.Config) (*pgxpool.Pool, error) {
	opt, err := pgxpool.ParseConfig(c.URL)
	if err != nil {
		return nil, fmt.Errorf("неверный DATABASE_URL")
	}
	opt.ConnConfig.RuntimeParams["timezone"] = "Asia/Almaty"
	db, err := pgxpool.NewWithConfig(ctx, opt)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(ctx); err == nil {
		err = Migrate(ctx, db, c.Demo)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(ctx context.Context, db *pgxpool.Pool, demo bool) error {
	tx, e := db.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(10425812); CREATE TABLE IF NOT EXISTS schema_migrations(name text PRIMARY KEY,applied_at timestamptz DEFAULT now())`); e != nil {
		return e
	}
	entries, _ := scripts.ReadDir("migrations")
	for _, f := range entries {
		var done bool
		if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM schema_migrations WHERE name=$1)", f.Name()).Scan(&done); e != nil {
			return e
		}
		if done {
			continue
		}
		if demo || f.Name() != "002_demo.sql" {
			b, err := scripts.ReadFile("migrations/" + f.Name())
			if err != nil {
				return err
			}
			if _, e = tx.Exec(ctx, string(b)); e != nil {
				return fmt.Errorf("migration %s: %w", f.Name(), e)
			}
		}
		if _, e = tx.Exec(ctx, "INSERT INTO schema_migrations(name) VALUES($1)", f.Name()); e != nil {
			return e
		}
	}
	return tx.Commit(ctx)
}

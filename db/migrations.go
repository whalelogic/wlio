package db

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var userMigrationFiles embed.FS

type migration struct {
	name string
	sql  string
}

// Migrate applies each .sql file at the root of migrations in lexical order.
// Each file is applied once and recorded in schema_migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}

	files, err := loadMigrations(migrations)
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
		return fmt.Errorf("create migration tracking table: %w", err)
	}

	for _, file := range files {
		if err := applyMigration(ctx, pool, file); err != nil {
			return err
		}
	}
	return nil
}

// MigrateUserSchema applies this module's shared users table migration.
func MigrateUserSchema(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := fs.Sub(userMigrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("load embedded user migrations: %w", err)
	}
	return Migrate(ctx, pool, migrations)
}

func applyMigration(ctx context.Context, pool *pgxpool.Pool, file migration) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %q: %w", file.name, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('pg-user-service:migrations'))`); err != nil {
		return fmt.Errorf("lock migration %q: %w", file.name, err)
	}

	var applied bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE id = $1)`, file.name).Scan(&applied); err != nil {
		return fmt.Errorf("check migration %q: %w", file.name, err)
	}
	if applied {
		return nil
	}
	if _, err := tx.Exec(ctx, file.sql); err != nil {
		return fmt.Errorf("apply migration %q: %w", file.name, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (id) VALUES ($1)`, file.name); err != nil {
		return fmt.Errorf("record migration %q: %w", file.name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %q: %w", file.name, err)
	}
	return nil
}

func loadMigrations(migrations fs.FS) ([]migration, error) {
	if migrations == nil {
		return nil, errors.New("migration filesystem is nil")
	}

	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}

	files := make([]migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		sql, err := fs.ReadFile(migrations, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", entry.Name(), err)
		}
		if strings.TrimSpace(string(sql)) == "" {
			return nil, fmt.Errorf("migration %q is empty", entry.Name())
		}
		files = append(files, migration{name: entry.Name(), sql: string(sql)})
	}
	return files, nil
}

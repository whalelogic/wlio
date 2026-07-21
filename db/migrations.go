package db

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var userMigrationFiles embed.FS

const migrationLockSQL = `SELECT pg_advisory_xact_lock(hashtext('pg-user-service:migrations'))`

type migration struct {
	name     string
	sql      string
	checksum string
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
	if err := prepareMigrationTracking(ctx, pool); err != nil {
		return err
	}

	for _, file := range files {
		if err := applyMigration(ctx, pool, file); err != nil {
			return err
		}
	}
	return nil
}

func prepareMigrationTracking(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration tracking setup: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, migrationLockSQL); err != nil {
		return fmt.Errorf("lock migration tracking setup: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id TEXT PRIMARY KEY,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
		return fmt.Errorf("create migration tracking table: %w", err)
	}
	if _, err := tx.Exec(ctx, `ALTER TABLE schema_migrations ADD COLUMN IF NOT EXISTS checksum TEXT`); err != nil {
		return fmt.Errorf("add migration checksum column: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration tracking setup: %w", err)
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

	if _, err := tx.Exec(ctx, migrationLockSQL); err != nil {
		return fmt.Errorf("lock migration %q: %w", file.name, err)
	}

	var recordedChecksum *string
	err = tx.QueryRow(ctx, `SELECT checksum FROM schema_migrations WHERE id = $1`, file.name).Scan(&recordedChecksum)
	if err == nil {
		if recordedChecksum == nil || *recordedChecksum == "" {
			if _, err := tx.Exec(ctx, `UPDATE schema_migrations SET checksum = $1 WHERE id = $2`, file.checksum, file.name); err != nil {
				return fmt.Errorf("record migration checksum %q: %w", file.name, err)
			}
		}
		if recordedChecksum != nil && *recordedChecksum != "" && *recordedChecksum != file.checksum {
			return fmt.Errorf("migration %q checksum changed", file.name)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %q checksum verification: %w", file.name, err)
		}
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("check migration %q: %w", file.name, err)
	}
	if _, err := tx.Exec(ctx, file.sql); err != nil {
		return fmt.Errorf("apply migration %q: %w", file.name, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (id, checksum) VALUES ($1, $2)`, file.name, file.checksum); err != nil {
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
		files = append(files, migration{
			name:     entry.Name(),
			sql:      string(sql),
			checksum: checksum(sql),
		})
	}
	return files, nil
}

func checksum(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

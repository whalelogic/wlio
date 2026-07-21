// Package db provides reusable PostgreSQL connection and migration helpers.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config configures a PostgreSQL connection pool. Zero-valued pool settings
// retain pgxpool's defaults.
type Config struct {
	DSN               string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

// Open creates a PostgreSQL connection pool. Call HealthCheck after opening
// when the application needs to verify that the database is reachable.
func Open(ctx context.Context, config Config) (*pgxpool.Pool, error) {
	poolConfig, err := config.poolConfig()
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}

	return pool, nil
}

// HealthCheck verifies that the database is reachable.
func HealthCheck(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL database: %w", err)
	}
	return nil
}

// WithTx executes fn in a transaction. It rolls back when fn returns an error
// and commits only after fn completes successfully.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	if pool == nil {
		return errors.New("PostgreSQL pool is nil")
	}
	if fn == nil {
		return errors.New("transaction function is nil")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(tx); err != nil {
		return fmt.Errorf("run transaction: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (config Config) poolConfig() (*pgxpool.Config, error) {
	if config.DSN == "" {
		return nil, errors.New("PostgreSQL DSN is required")
	}
	if config.MaxConns < 0 || config.MinConns < 0 {
		return nil, errors.New("PostgreSQL connection limits cannot be negative")
	}
	if config.MaxConnLifetime < 0 || config.MaxConnIdleTime < 0 || config.HealthCheckPeriod < 0 {
		return nil, errors.New("PostgreSQL connection durations cannot be negative")
	}

	poolConfig, err := pgxpool.ParseConfig(config.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL DSN: %w", err)
	}
	if config.MaxConns > 0 {
		poolConfig.MaxConns = config.MaxConns
	}
	if config.MinConns > 0 {
		poolConfig.MinConns = config.MinConns
	}
	if config.MaxConnLifetime > 0 {
		poolConfig.MaxConnLifetime = config.MaxConnLifetime
	}
	if config.MaxConnIdleTime > 0 {
		poolConfig.MaxConnIdleTime = config.MaxConnIdleTime
	}
	if config.HealthCheckPeriod > 0 {
		poolConfig.HealthCheckPeriod = config.HealthCheckPeriod
	}
	if poolConfig.MinConns > poolConfig.MaxConns {
		return nil, errors.New("PostgreSQL minimum connections cannot exceed maximum connections")
	}

	return poolConfig, nil
}

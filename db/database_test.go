package db

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestPoolConfigAppliesOverrides(t *testing.T) {
	t.Parallel()

	poolConfig, err := (Config{
		DSN:               "postgres://user:password@localhost:5432/example",
		MaxConns:          10,
		MinConns:          2,
		MaxConnLifetime:   time.Hour,
		MaxConnIdleTime:   time.Minute,
		HealthCheckPeriod: 30 * time.Second,
	}).poolConfig()
	if err != nil {
		t.Fatalf("poolConfig() error = %v", err)
	}

	if poolConfig.MaxConns != 10 || poolConfig.MinConns != 2 {
		t.Fatalf("connection limits = (%d, %d), want (10, 2)", poolConfig.MaxConns, poolConfig.MinConns)
	}
	if poolConfig.MaxConnLifetime != time.Hour {
		t.Fatalf("MaxConnLifetime = %s, want %s", poolConfig.MaxConnLifetime, time.Hour)
	}
}

func TestPoolConfigRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	tests := []Config{
		{},
		{DSN: "postgres://localhost/example", MaxConns: -1},
		{DSN: "postgres://localhost/example", MaxConnLifetime: -time.Second},
		{DSN: "postgres://localhost/example", MaxConns: 1, MinConns: 2},
	}
	for _, config := range tests {
		if _, err := config.poolConfig(); err == nil {
			t.Errorf("poolConfig(%+v) error = nil, want error", config)
		}
	}
}

func TestNilPoolGuards(t *testing.T) {
	t.Parallel()

	if err := HealthCheck(context.Background(), nil); err == nil {
		t.Fatal("HealthCheck(nil) error = nil, want error")
	}
	if err := WithTx(context.Background(), nil, func(_ pgx.Tx) error { return nil }); err == nil {
		t.Fatal("WithTx(nil) error = nil, want error")
	}
}

func TestLoadMigrations(t *testing.T) {
	t.Parallel()

	migrations, err := loadMigrations(fstest.MapFS{
		"0002_second.sql": {Data: []byte("SELECT 2;")},
		"0001_first.sql":  {Data: []byte("SELECT 1;")},
		"notes.txt":       {Data: []byte("ignored")},
	})
	if err != nil {
		t.Fatalf("loadMigrations() error = %v", err)
	}
	if len(migrations) != 2 {
		t.Fatalf("migration count = %d, want 2", len(migrations))
	}
	if migrations[0].name != "0001_first.sql" || migrations[1].name != "0002_second.sql" {
		t.Fatalf("migration order = %#v, want lexical order", migrations)
	}
	if migrations[0].checksum == "" || migrations[1].checksum == "" {
		t.Fatalf("migration checksums = %#v, want non-empty checksums", migrations)
	}
	if migrations[0].checksum == migrations[1].checksum {
		t.Fatalf("migration checksums = %#v, want distinct checksums", migrations)
	}
}

func TestLoadMigrationsRejectsEmptySQL(t *testing.T) {
	t.Parallel()

	_, err := loadMigrations(fstest.MapFS{
		"0001_empty.sql": {Data: []byte(" \n\t")},
	})
	if err == nil {
		t.Fatal("loadMigrations() error = nil, want error")
	}
}

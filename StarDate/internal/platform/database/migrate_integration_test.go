package database

import (
	"context"
	"os"
	"testing"
	"testing/fstest"
	"time"

	migrations "stardate.app/backend/migrations/postgres"
)

func TestPostgresMigrations(t *testing.T) {
	if os.Getenv("STARDATE_TEST_DATABASE_URL") == "" {
		t.Skip("STARDATE_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := OpenFromEnv(ctx, func(key string) string {
		if key == "DATABASE_URL" {
			return os.Getenv("STARDATE_TEST_DATABASE_URL")
		}
		return ""
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS platform CASCADE"); err != nil {
		t.Fatalf("reset test schema: %v", err)
	}

	applied, err := Migrate(ctx, pool.Pool, migrations.FS)
	if err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	if len(applied) != 2 || applied[0] != "000001" || applied[1] != "000002" {
		t.Fatalf("applied migrations = %v", applied)
	}
	applied, err = Migrate(ctx, pool.Pool, migrations.FS)
	if err != nil {
		t.Fatalf("repeat migrations: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("repeated migrations = %v, want none", applied)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM platform.schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count migration ledger: %v", err)
	}
	if count != 2 {
		t.Fatalf("migration ledger count = %d, want 2", count)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM pg_extension WHERE extname = 'postgis'").Scan(&count); err != nil {
		t.Fatalf("check PostGIS: %v", err)
	}
	if count != 1 {
		t.Fatalf("PostGIS extension count = %d, want 1", count)
	}

	modified := fstest.MapFS{
		"000001_enable_postgis.sql": {Data: []byte("SELECT 1;")},
	}
	if _, err := Migrate(ctx, pool.Pool, modified); err == nil {
		t.Fatal("Migrate accepted a modified applied migration")
	}
}

package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationLockID int64 = 0x5354415244415445

var migrationNamePattern = regexp.MustCompile(`^[0-9]{6}_[a-z0-9_]+\.sql$`)

type migrationFile struct {
	version string
	sql     string
	sum     string
}

func Migrate(ctx context.Context, pool *pgxpool.Pool, source fs.FS) (applied []string, returnErr error) {
	if pool == nil {
		return nil, fmt.Errorf("database pool is required")
	}
	files, err := readMigrations(source)
	if err != nil {
		return nil, err
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire migration connection: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrationLockID); err != nil {
		return nil, fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, "SELECT pg_advisory_unlock($1)", migrationLockID); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("release migration lock: %w", err))
		}
	}()

	if _, err := conn.Exec(ctx, `
		CREATE SCHEMA IF NOT EXISTS platform;
		CREATE TABLE IF NOT EXISTS platform.schema_migrations (
			version TEXT PRIMARY KEY,
			checksum TEXT NOT NULL CHECK (length(checksum) = 64),
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`); err != nil {
		return nil, fmt.Errorf("initialize migration ledger: %w", err)
	}

	existing := make(map[string]string)
	rows, err := conn.Query(ctx, "SELECT version, checksum FROM platform.schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("read migration ledger: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var version, checksum string
		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, fmt.Errorf("scan migration ledger: %w", err)
		}
		existing[version] = checksum
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate migration ledger: %w", err)
	}

	for _, file := range files {
		checksum, ok := existing[file.version]
		if ok {
			if checksum != file.sum {
				return nil, fmt.Errorf("migration %s checksum differs from ledger", file.version)
			}
			continue
		}
		if err := applyMigration(ctx, conn, file); err != nil {
			return nil, err
		}
		applied = append(applied, file.version)
	}
	return applied, nil
}

func applyMigration(ctx context.Context, conn *pgxpool.Conn, file migrationFile) (returnErr error) {
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", file.version, err)
	}
	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(context.Background()); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				returnErr = errors.Join(returnErr, fmt.Errorf("rollback migration %s: %w", file.version, err))
			}
		}
	}()
	if _, err := tx.Exec(ctx, file.sql); err != nil {
		return fmt.Errorf("apply migration %s: %w", file.version, err)
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO platform.schema_migrations (version, checksum) VALUES ($1, $2)",
		file.version, file.sum,
	); err != nil {
		return fmt.Errorf("record migration %s: %w", file.version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", file.version, err)
	}
	committed = true
	return nil
}

func readMigrations(source fs.FS) ([]migrationFile, error) {
	if source == nil {
		return nil, fmt.Errorf("migration source is required")
	}
	entries, err := fs.ReadDir(source, ".")
	if err != nil {
		return nil, fmt.Errorf("read migration source: %w", err)
	}
	files := make([]migrationFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !migrationNamePattern.MatchString(name) {
			return nil, fmt.Errorf("invalid migration filename %q", name)
		}
		content, err := fs.ReadFile(source, name)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", name, err)
		}
		sum := sha256.Sum256(content)
		files = append(files, migrationFile{
			version: strings.SplitN(name, "_", 2)[0],
			sql:     string(content),
			sum:     hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].version < files[j].version })
	for index := 1; index < len(files); index++ {
		if files[index-1].version == files[index].version {
			return nil, fmt.Errorf("duplicate migration version %s", files[index].version)
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("migration source is empty")
	}
	return files, nil
}

// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package db

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMigrationPairsAndHeaders(t *testing.T) {
	migrationsDir := repoPath(t, "db", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}

	ups := map[string]string{}
	downs := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		path := filepath.Join(migrationsDir, name)
		assertMigrationHeader(t, path)

		switch {
		case strings.HasSuffix(name, ".up.sql"):
			ups[strings.TrimSuffix(name, ".up.sql")] = path
		case strings.HasSuffix(name, ".down.sql"):
			downs[strings.TrimSuffix(name, ".down.sql")] = path
		}
	}

	if len(ups) == 0 {
		t.Fatal("no up migrations found")
	}
	for key := range ups {
		if downs[key] == "" {
			t.Fatalf("missing down migration for %s", key)
		}
	}
	for key := range downs {
		if ups[key] == "" {
			t.Fatalf("missing up migration for %s", key)
		}
	}
}

func TestMigrationsApplyAndReverse(t *testing.T) {
	dsn := os.Getenv("MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MIGRATION_TEST_DATABASE_URL to run destructive migration apply/reverse smoke test against a disposable database")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()

	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	defer conn.Release()

	schema := "overtake_migration_smoke"
	if _, err := conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE"); err != nil {
		t.Fatalf("drop old schema: %v", err)
	}
	if _, err := conn.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	defer conn.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE")

	if _, err := conn.Exec(ctx, "SET search_path TO "+schema+", public"); err != nil {
		t.Fatalf("set search path: %v", err)
	}

	migrations := migrationFiles(t)
	for _, path := range migrations.ups {
		execSQLFile(t, ctx, conn.Conn(), path)
	}
	for i := len(migrations.downs) - 1; i >= 0; i-- {
		execSQLFile(t, ctx, conn.Conn(), migrations.downs[i])
	}

	var tableCount int
	if err := conn.QueryRow(ctx, `
		SELECT count(*)
		FROM information_schema.tables
		WHERE table_schema = $1
	`, schema).Scan(&tableCount); err != nil {
		t.Fatalf("count schema tables: %v", err)
	}
	if tableCount != 0 {
		t.Fatalf("tables remaining after reverse migrations = %d, want 0", tableCount)
	}
}

type migrationSet struct {
	ups   []string
	downs []string
}

func migrationFiles(t *testing.T) migrationSet {
	t.Helper()
	migrationsDir := repoPath(t, "db", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}

	var migrations migrationSet
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(migrationsDir, entry.Name())
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			migrations.ups = append(migrations.ups, path)
		}
		if strings.HasSuffix(entry.Name(), ".down.sql") {
			migrations.downs = append(migrations.downs, path)
		}
	}
	sort.Strings(migrations.ups)
	sort.Strings(migrations.downs)
	return migrations
}

func execSQLFile(t *testing.T, ctx context.Context, execer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, path string) {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	for _, statement := range strings.Split(string(contents), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := execer.Exec(ctx, statement); err != nil {
			t.Fatalf("execute %s: %v\nstatement:\n%s", path, err, statement)
		}
	}
}

func assertMigrationHeader(t *testing.T, path string) {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	lines := strings.SplitN(string(contents), "\n", 3)
	if len(lines) < 2 {
		t.Fatalf("%s missing mandatory header", path)
	}
	if lines[0] != "-- Overtake — Speed Tracker & Trip Ranking App" || lines[1] != "-- SPDX-License-Identifier: UNLICENSED" {
		t.Fatalf("%s has invalid mandatory header", path)
	}
}

func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../../.."))
	all := append([]string{root}, parts...)
	return filepath.Join(all...)
}

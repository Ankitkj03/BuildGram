package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func Connect() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			getenv("POSTGRES_HOST", "localhost"),
			getenv("POSTGRES_PORT", "5432"),
			getenv("POSTGRES_USER", "buildgram"),
			getenv("POSTGRES_PASSWORD", "buildgram"),
			getenv("POSTGRES_DB", "buildgram"),
		)
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	Pool = pool
	return nil
}

func RunMigrations(migrationsDir string) error {
	_, err := Pool.Exec(context.Background(), `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, fname := range files {
		var count int
		err := Pool.QueryRow(context.Background(),
			"SELECT COUNT(*) FROM schema_migrations WHERE filename=$1", fname,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", fname, err)
		}
		if count > 0 {
			continue
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, fname))
		if err != nil {
			return fmt.Errorf("read %s: %w", fname, err)
		}

		if _, err := Pool.Exec(context.Background(), string(content)); err != nil {
			return fmt.Errorf("apply %s: %w", fname, err)
		}

		if _, err := Pool.Exec(context.Background(),
			"INSERT INTO schema_migrations(filename) VALUES($1)", fname,
		); err != nil {
			return fmt.Errorf("record migration %s: %w", fname, err)
		}

		fmt.Printf("applied migration: %s\n", fname)
	}
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

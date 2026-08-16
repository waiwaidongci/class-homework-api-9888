package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"class-homework-api/internal/config"
	"class-homework-api/internal/pkg/database"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`); err != nil {
		log.Fatalf("create schema_migrations: %v", err)
	}

	migrationsDir := envOrDefault("MIGRATIONS_DIR", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		log.Fatalf("read migrations directory: %v", err)
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		files = append(files, entry.Name())
	}
	sort.Strings(files)

	conn, err := pool.Acquire(ctx)
	if err != nil {
		log.Fatalf("acquire migration connection: %v", err)
	}
	defer conn.Release()
	pgConn := conn.Conn().PgConn()

	for _, file := range files {
		version := strings.TrimSuffix(file, ".sql")
		var exists bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM schema_migrations WHERE version = $1
			)
		`, version).Scan(&exists); err != nil {
			log.Fatalf("check migration %s: %v", version, err)
		}
		if exists {
			log.Printf("skip %s (already applied)", version)
			continue
		}

		sqlBytes, err := os.ReadFile(filepath.Join(migrationsDir, file))
		if err != nil {
			log.Fatalf("read migration %s: %v", file, err)
		}

		log.Printf("apply %s", version)
		if _, err := pgConn.Exec(ctx, string(sqlBytes)).ReadAll(); err != nil {
			log.Fatalf("apply migration %s: %v", version, err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO schema_migrations (version) VALUES ($1)
		`, version); err != nil {
			log.Fatalf("record migration %s: %v", version, err)
		}
	}

	fmt.Println("migrations complete")
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/StradaOne/messenger/gateway/pkg/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run cmd/migrate/main.go [up|down]")
	}

	direction := os.Args[1]
	if direction != "up" && direction != "down" {
		log.Fatal("Direction must be 'up' or 'down'")
	}

	cfg := config.Load()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	migrations, err := getMigrationFiles(direction)
	if err != nil {
		log.Fatal("Failed to read migrations:", err)
	}

	for _, migration := range migrations {
		log.Printf("Running migration: %s\n", migration.name)

		content, err := os.ReadFile(migration.path)
		if err != nil {
			log.Fatalf("Failed to read migration file %s: %v", migration.path, err)
		}

		if _, err := db.Exec(string(content)); err != nil {
			log.Fatalf("Failed to execute migration %s: %v", migration.name, err)
		}

		log.Printf("✅ Completed: %s\n", migration.name)
	}

	log.Println("✅ All migrations completed successfully")
}

type migration struct {
	name string
	path string
}

func getMigrationFiles(direction string) ([]migration, error) {
	migrationsDir := "migrations"
	suffix := fmt.Sprintf(".%s.sql", direction)

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return nil, err
	}

	var migrations []migration
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if strings.HasSuffix(file.Name(), suffix) {
			migrations = append(migrations, migration{
				name: file.Name(),
				path: filepath.Join(migrationsDir, file.Name()),
			})
		}
	}

	sort.Slice(migrations, func(i, j int) bool {
		if direction == "up" {
			return migrations[i].name < migrations[j].name
		}
		return migrations[i].name > migrations[j].name
	})

	return migrations, nil
}

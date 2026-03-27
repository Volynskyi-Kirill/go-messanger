package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"

	"github.com/StradaOne/messenger/gateway/pkg/config"
)

const (
	argUp         = "up"
	argDown       = "down"
	migrationsDir = "migrations"
	binaryName    = "migrate"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: go run cmd/migrate-cli/main.go [%s|%s]", argUp, argDown)
	}

	direction := os.Args[1]
	if direction != argUp && direction != argDown {
		log.Fatalf("Direction must be '%s' or '%s'", argUp, argDown)
	}

	if _, err := exec.LookPath(binaryName); err != nil {
		log.Fatalf("%s binary not found in PATH: %v", binaryName, err)
	}

	cfg := config.Load()
	databaseURL := buildDatabaseURL(cfg)

	cmd := exec.Command(
		binaryName,
		"-path", migrationsDir,
		"-database", databaseURL,
		direction,
	)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("Running migrate %s...", direction)
	if err := cmd.Run(); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("✅ Migrations completed successfully")
}

func buildDatabaseURL(cfg *config.Config) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		url.QueryEscape(cfg.Database.User),
		url.QueryEscape(cfg.Database.Password),
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)
}

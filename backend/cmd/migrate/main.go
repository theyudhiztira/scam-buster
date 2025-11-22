package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/scam-buster/backend/internal/utils"
)

func main() {
	var (
		command        string
		steps          int
		version        int
		migrationsPath string
	)

	flag.StringVar(&command, "cmd", "up", "Migration command: up, down, steps, version, force")
	flag.IntVar(&steps, "steps", 1, "Number of migration steps (for steps command)")
	flag.IntVar(&version, "version", 0, "Version to force (for force command)")
	flag.StringVar(&migrationsPath, "path", "./migrations", "Path to migrations directory")
	flag.Parse()

	config := utils.LoadConfig()
	runner := utils.NewMigrationRunner(&config.Database, migrationsPath)

	switch command {
	case "up":
		if err := runner.Up(); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
		fmt.Println("✓ Migrations applied successfully")

	case "down":
		if err := runner.Down(); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		fmt.Println("✓ Migrations rolled back successfully")

	case "steps":
		if err := runner.Steps(steps); err != nil {
			log.Fatalf("Migration steps failed: %v", err)
		}
		fmt.Printf("✓ Applied %d migration steps\n", steps)

	case "version":
		v, dirty, err := runner.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		if dirty {
			fmt.Printf("Current version: %d (dirty)\n", v)
		} else {
			fmt.Printf("Current version: %d\n", v)
		}

	case "force":
		if version == 0 {
			log.Fatal("Version flag is required for force command")
		}
		if err := runner.Force(version); err != nil {
			log.Fatalf("Force migration failed: %v", err)
		}
		fmt.Printf("✓ Forced migration to version %d\n", version)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		fmt.Println("Available commands: up, down, steps, version, force")
		os.Exit(1)
	}
}

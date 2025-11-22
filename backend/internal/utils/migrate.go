package utils

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

type MigrationRunner struct {
	migrationsPath string
	databaseURL    string
}

func NewMigrationRunner(config *DatabaseConfig, migrationsPath string) *MigrationRunner {
	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Name,
		config.SSLMode,
	)

	return &MigrationRunner{
		migrationsPath: migrationsPath,
		databaseURL:    databaseURL,
	}
}

func (r *MigrationRunner) Up() error {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", r.migrationsPath),
		r.databaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	if err == migrate.ErrNoChange {
		log.Println("No new migrations to apply")
	} else {
		log.Println("Migrations applied successfully")
	}

	return nil
}

func (r *MigrationRunner) Down() error {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", r.migrationsPath),
		r.databaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}
	defer m.Close()

	if err := m.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}

	log.Println("Migrations rolled back successfully")
	return nil
}

func (r *MigrationRunner) Steps(n int) error {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", r.migrationsPath),
		r.databaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}
	defer m.Close()

	if err := m.Steps(n); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply %d migration steps: %w", n, err)
	}

	log.Printf("Applied %d migration steps successfully\n", n)
	return nil
}

func (r *MigrationRunner) Version() (uint, bool, error) {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", r.migrationsPath),
		r.databaseURL,
	)
	if err != nil {
		return 0, false, fmt.Errorf("failed to create migration instance: %w", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return 0, false, fmt.Errorf("failed to get migration version: %w", err)
	}

	return version, dirty, nil
}

func (r *MigrationRunner) Force(version int) error {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", r.migrationsPath),
		r.databaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}
	defer m.Close()

	if err := m.Force(version); err != nil {
		return fmt.Errorf("failed to force version %d: %w", version, err)
	}

	log.Printf("Forced migration version to %d\n", version)
	return nil
}

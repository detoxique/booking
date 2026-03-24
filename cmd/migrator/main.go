package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var storagePath, migrationsPath string

	if os.Getenv("ENV") != "local" {
		storagePath = "postgres://" +
			os.Getenv("DB_USER") + ":" +
			os.Getenv("DB_PASSWORD") + "@db:5432/" +
			os.Getenv("DB") + "?sslmode=disable"
	}
	migrationsPath = "./migrations"

	if storagePath == "" {
		panic("storage path is required")
	}

	m, err := migrate.New(
		"file://"+migrationsPath,
		storagePath,
	)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("No new migrations to apply")
			return
		}
		panic(err)
	}
}

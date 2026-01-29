package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gargulitaaa/finance-analyzer/internal/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	var dir string
	var direction string
	var steps int
	var force int
	flag.StringVar(&dir, "dir", "./migrations", "migrations directory")
	flag.StringVar(&direction, "direction", "up", "up|down|version|force")
	flag.IntVar(&steps, "steps", 0, "steps for down (default 1)")
	flag.IntVar(&force, "force", 0, "force version (only for direction=force)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	dsn := cfg.DB.DSN
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()
	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		log.Fatal(err)
	}

	sourceURL := "file://" + strings.TrimPrefix(dir, "./")
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		log.Fatal(err)
	}
	defer m.Close()

	switch direction {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
		fmt.Println("migrations applied")
	case "down":
		if steps <= 0 {
			steps = 1
		}
		if err := m.Steps(-steps); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
		fmt.Println("migrations rolled back")
	case "version":
		v, dirty, err := m.Version()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("version=%d dirty=%v\n", v, dirty)
	case "force":
		if err := m.Force(force); err != nil {
			log.Fatal(err)
		}
		fmt.Println("forced")
	default:
		fmt.Fprintln(os.Stderr, "unknown direction")
		os.Exit(2)
	}
}

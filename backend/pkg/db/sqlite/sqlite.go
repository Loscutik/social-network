package sqlite

import (
	"database/sql"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() { // have go-migrate run all the up migrations
	DB = openDatabase()
	if err := applyUpMigrations(); err != nil && err != migrate.ErrNoChange { // this migrates all the way to the latest version
		log.Fatal(err)
	}
	/* if err := applySpecificMigrations(0); err != nil && err != migrate.ErrNoChange { // this migrates either up or down from the current ver based on the number argument, <0 migrates down versions, >0 migrates up.
		log.Fatal(err)
	} */
}

func openDatabase() *sql.DB {
	database, err := sql.Open("sqlite3", "pkg/db/social-network.db")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

func applyUpMigrations() error {
	driver, err := sqlite3.WithInstance(DB, &sqlite3.Config{})
	if err != nil {
		log.Println("error opening driver")
		return err
	}
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		log.Println("error creating instance")
		return err
	}
	if err = migration.Up(); err != nil {
		log.Println("error migrating database")
		return err
	}
	return err
}

func applySpecificMigrations(amount int) error {
	driver, err := sqlite3.WithInstance(DB, &sqlite3.Config{})
	if err != nil {
		log.Println("error opening driver")
		return err
	}
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		log.Println("error creating instance")
		return err
	}
	if err = migration.Steps(amount); err != nil { // if there is no change, then it continues starting the DB
		log.Println("error migrating database")
		return err
	}
	return err
}

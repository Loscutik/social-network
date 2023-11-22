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
	//applyUpMigrations()
	//applyDownMigrations()
}

func openDatabase() *sql.DB {
	database, err := sql.Open("sqlite3", "pkg/db/social-network.db")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

func applyUpMigrations() {
	driver, err := sqlite3.WithInstance(DB, &sqlite3.Config{})
	if err != nil {
		log.Println("error opening driver")
		log.Fatal(err)
		return
	}
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		log.Println("error creating instance")
		log.Fatal(err)
		return
	}
	err = migration.Up()
	if err != nil {
		log.Println("error migrating database")
		log.Fatal(err)
		return
	}
}

func applyDownMigrations() {
	driver, err := sqlite3.WithInstance(DB, &sqlite3.Config{})
	if err != nil {
		log.Println("error opening driver")
		log.Fatal(err)
		return
	}
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		log.Println("error creating instance")
		log.Fatal(err)
		return
	}
	if err = migration.Down(); err != nil {
		log.Println("error migrating database")
		log.Fatal(err)
		return
	}
}

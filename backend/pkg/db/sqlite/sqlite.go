package sqlite

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() { // have go-migrate run all the up migrations
	DB = openDatabase()
	driver, err := sqlite3.WithInstance(DB, &sqlite3.Config{})
	if err != nil {
		fmt.Println("error opening driver")
		log.Fatal(err)
		return
	}
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		fmt.Println("schenez")
		log.Fatal(err)
		return
	}
	fmt.Println(migration)
	err = migration.Up()
	if err != nil {
		log.Fatal(err)
		return
	}
	/*schema, err := os.ReadFile("../migrations/sqlite/YAADAYAADA.sql") // TODO: create a schema based on migrations
	if err != nil {
		log.Fatal(err)
		return
		"sqlite3://pkg/db/migrations/sqlite?query"
	}*/
}

func openDatabase() *sql.DB {
	database, err := sql.Open("sqlite3", "pkg/db/social-network.db")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

/*
 driver, _ := sqlite3.WithInstance(DB, &sqlite3.Config{})
	migration, err := migrate.NewWithDatabaseInstance(
		"pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		fmt.Println("schenez")
		log.Fatal(err)
		return
	}
*/

package sqlite

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	DB = openDatabase()
	driver, _ := sqlite3.WithInstance(DB, &sqlite3.Config{})
	fmt.Println(driver.Version())
	migration, err := migrate.NewWithDatabaseInstance(
		"file://pkg/db/migrations/sqlite",
		"sqlite3", driver)
	if err != nil {
		fmt.Println("schenez")
		log.Fatal(err)
		return
	}
	fmt.Println(migration)
	/*schema, err := os.ReadFile("../migrations/sqlite/YAADAYAADA.sql") // TODO: create a schema based on migrations
	if err != nil {
		log.Fatal(err)
		return
		"sqlite3://pkg/db/migrations/sqlite?query"
	}*/
	_, err = DB.Exec("")
	if err != nil {
		log.Fatal(err)
		return
	}
}

func openDatabase() *sql.DB {
	database, err := sql.Open("sqlite3", "pkg/db/forum.db")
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

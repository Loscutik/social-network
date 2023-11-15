package sqlite

import (
	"database/sql"
	"log"
	"os"
)

var DB *sql.DB

func InitDB() {
	DB = openDatabase()
	schema, err := os.ReadFile("backend/database/schemas/tables.sql") // TODO: create a schema based on migrations
	if err != nil {
		log.Println(err)
		return
	}
	_, err = DB.Exec(string(schema))
	if err != nil {
		log.Println(err)
		return
	}
}

func openDatabase() *sql.DB {
	database, err := sql.Open("sqlite3", "backend/database/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	return database
}

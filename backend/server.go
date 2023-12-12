package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/routes"
)

var port = "8000" // DB   *sqlite.DBModel

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile) // set flags in log package to print out file/line number on errors
	var err error

	// app keeps all dependences used by handlers
	app, err := application.New()
	if err != nil {
		app.ErrLog.Fatalln(err)
	}

	testDB, err := parseArgs() // parse arguments,  default testDB is false
	if err != nil {
		app.ErrLog.Fatalln(err)
	}

	app.DBModel, err = sqlite.InitDB(testDB)
	if err != nil {
		app.ErrLog.Fatalf("Failed to initialize database: %v", err)
	}

	defer app.DBModel.DB.Close()

	mux := http.NewServeMux()
	mux = routes.CreateAPIroutes(mux, app)
	addr := fmt.Sprintf(":%s", port)
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     app.ErrLog,
	}
	app.Server = server

	log.Println("main: running server on port", port)
	if err := server.ListenAndServe(); err != nil {
		app.ErrLog.Fatalf("main: couldn't start server: %v\n", err)
	}
}

// Parses the program's arguments to obtain the server port. If no arguments found, it uses the 8000 port by default
// Usage: go run . --testdb
func parseArgs() (testDB bool, err error) {
	usage := `wrong arguments
	Usage: go run ./app [OPTIONS]
	OPTIONS: 
			--testdb drop the existing DB and start with the test DB`
	flag.BoolVar(&testDB, "testdb", false, "--testdb if you want drop the existing DB and start with the test DB")
	flag.Parse()
	if flag.NArg() > 0 {
		return false, fmt.Errorf(usage)
	}

	return
}

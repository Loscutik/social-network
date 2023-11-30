package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/routes"
)

var (
	port = "8000"
	//DB   *sqlite.DBModel
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile) // set flags in log package to print out file/line number on errors
	var err error
	appDB, err := sqlite.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	defer appDB.DB.Close()

	mux := http.NewServeMux()
	mux = routes.CreateAPIroutes(mux,appDB)
	addr := fmt.Sprintf(":%s", port)
	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	log.Println("main: running server on port", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("main: couldn't start server: %v\n", err)
	}
}

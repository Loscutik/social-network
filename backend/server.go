package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/pkg/routes"
)

func main() {
	mux := http.NewServeMux()
	mux = routes.CreateAPIroutes(mux)
	port, ok := os.LookupEnv("PORT")
	if !ok {
		port = "8000"
	}

	addr := fmt.Sprintf(":%s", port)
	server := http.Server{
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

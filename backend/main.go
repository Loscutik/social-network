package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux = createAPIroutes(mux)

	port, ok := os.LookupEnv("PORT")
	if !ok {
		port = "8080"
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

func logging(next http.Handler) http.Handler { // middleware, to check authorization for example
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)
		next.ServeHTTP(w, r)
		log.Println(req, "completed in", time.Since(start))
	})
}

func loadInitial() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// for requests that load the initial page?
		w.WriteHeader(http.StatusOK)
	})
}

func createAPIroutes(mux *http.ServeMux) *http.ServeMux {
	mux.Handle("/loadInitial", logging(loadInitial()))
	return mux
}

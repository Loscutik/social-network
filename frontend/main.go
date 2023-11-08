package main

import (
	"log"
	"net/http"
)

const address = ":8080"

func main() {
	mux := createServeMux()
	if err := http.ListenAndServe(address, mux); err != nil {
		log.Println(err)
	}
}

func createServeMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux = routeMux(mux)
	return mux
}

func routeMux(mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc("/", mainHandler)
	return mux
}

func mainHandler(w http.ResponseWriter, r *http.Request) {

}

package routes

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func middleware(next http.Handler) http.Handler { // middleware, to check authorization for example
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)
		next.ServeHTTP(w, r)
		log.Println(req, "completed in", time.Since(start))
	})
}

func CreateAPIroutes(mux *http.ServeMux) *http.ServeMux {
	mux.Handle("/loadInitial", middleware(GetUserPosts()))
	return mux
}

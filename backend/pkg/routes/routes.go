package routes

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/pkg/handlers"
)

func routerMiddleware(next http.Handler) http.Handler { // middleware, to check authorization for example
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)
		next.ServeHTTP(w, r)
		log.Println(req, "completed in", time.Since(start))
	})
}

func CreateAPIroutes(mux *http.ServeMux) *http.ServeMux {
	mux.Handle("/getUserPosts", routerMiddleware(handlers.GetUserPosts()))
	return mux
}

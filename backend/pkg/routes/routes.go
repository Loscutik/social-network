package routes

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/handlers"
)

func routerMiddleware(next http.Handler) http.Handler { // middleware, to check authentication
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("userLoggedIn")
		if err == nil { // if no cookie in request header, direct to main page, TODO: change to err != nil when cookies are working
			log.Println("error with cookies/user not logged in")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fmt.Println(cookie) //check if cookie exists in the sessions table, if not, redirect user to login page
		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)
		next.ServeHTTP(w, r)
		log.Println(req, "completed in", time.Since(start))

	})
}

func CreateAPIroutes(mux *http.ServeMux) *http.ServeMux {
	mux.Handle("/getUserPosts", routerMiddleware(handlers.GetUserPosts()))
	mux.Handle("/loginUser", routerMiddleware(handlers.LoginUser()))
	mux.Handle("/registerUser", routerMiddleware(handlers.RegisterUser()))
	mux.Handle("/websocket", routerMiddleware(handlers.WebsocketConnectionHandler())) //websocket stuff here
	return mux
}

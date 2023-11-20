package routes

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/handlers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
)

func routerMiddleware(next http.Handler) http.Handler { // middleware, to check authentication
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//check if user has cookie
		cookie, err := r.Cookie("userLoggedIn")
		if err == nil { // if user does not have cookie in r header, direct to main page, TODO: change to err != nil when cookies are working
			log.Println("error with cookies/user not logged in")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		// TODO: Check if the cookie value exists in the sessions table, if not, redirect user to login page
		// TODO: code line below -> need to add query to database to get userID based on users uuid which we get from uuid
		userID, err := queries.getUserIDFromSession(cookie.Value)
		if err != nil {
			log.Println("error getting userID from session:", err)
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}

		fmt.Println(cookie)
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


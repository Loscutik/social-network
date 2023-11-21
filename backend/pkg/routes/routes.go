package routes

import (
	"fmt"
	"log"
	"net/http"
	"time"
	"context"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/handlers"
)

func routerMiddleware(next http.Handler) http.Handler { // middleware, to check authentication
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//check if user has cookie
		cookie, err := r.Cookie("userLoggedIn")
		if err == nil { // if user does not have cookie in r header, direct to main page, TODO: change to err != nil when cookies are working
			log.Println("Error getting cookie.")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		// TODO: Check if the cookie value exists in the sessions table, if not, redirect user to login page
		userID, err := queries.GetUserIDFromSession(cookie.Value)
		if err != nil {
			log.Println("Error getting userID from session:", err)
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}

		fmt.Println(cookie.Value, userID)
		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)

		// Store user information in the request context
		ctx := context.WithValue(r.Context(), "userID", userID)
		// Call the next handler in the chain with the updated context
		next.ServeHTTP(w, r.WithContext(ctx))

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

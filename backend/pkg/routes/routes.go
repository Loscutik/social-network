package routes

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	//"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/handlers"
)

func routerMiddleware(appDB *sqlite.DBModel, next http.Handler) http.Handler { // middleware, to check authentication
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		cookie, err := r.Cookie("userLoggedIn")
		if err != nil { // if user does not have cookie in r header, direct to main page
			log.Println("Error getting cookie:", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		user, err := appDB.GetUserBySession(cookie.Value) // check if a session with that session id exists
		if err != nil {
			log.Println("Error getting userID from session: ", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if user.ExpirySession.Before(time.Now()) {
			log.Println("Session is expired")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		start := time.Now()
		req := fmt.Sprintf("%s %s", r.Method, r.URL)
		log.Println(req)

		// Store user information in the request context
		ctx := context.WithValue(r.Context(), handlers.CTX_USER, user.ID)
		// Call the next handler in the chain with the updated context
		next.ServeHTTP(w, r.WithContext(ctx))

		log.Println(req, "completed in", time.Since(start))
	})
}

func CreateAPIroutes(mux *http.ServeMux, appDB *sqlite.DBModel) *http.ServeMux {
	// no auth stuff
	mux.Handle("/logout", handlers.LogoutUser(appDB))
	mux.Handle("/loginUser", handlers.LoginUser(appDB))
	mux.Handle("/registerUser", handlers.RegisterUser(appDB))

	// auth stuff
	mux.Handle("/getUserPosts", routerMiddleware(appDB, handlers.GetUserPosts(appDB))) // for when user profile is clicked
	mux.Handle("/submitPost", routerMiddleware(appDB, handlers.SubmitPost(appDB)))
	mux.Handle("/getAllPosts", routerMiddleware(appDB, handlers.GetAllPosts(appDB)))
	mux.Handle("/submitComment", routerMiddleware(appDB, handlers.SubmitComment(appDB)))
	mux.Handle("/websocket", routerMiddleware(appDB, handlers.WebsocketConnectionHandler())) // websocket stuff here
	mux.Handle("/checkAuth", routerMiddleware(appDB, passAuth()))                            // for initial page loading to check if a user is logged in
	return mux
}

func passAuth() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

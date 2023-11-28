package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func GetUserPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		fmt.Println("get user posts")
		userID, _ := r.Context().Value("userID").(string) //ok -> boolean true if userID string was found in the context
		posts, err := queries.GetUserPostsFromDB(userID)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		payload, err := json.Marshal(posts)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

func RegisterUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		fmt.Println("register user")
		body := models.UserCredentials{}
		err := json.NewDecoder(r.Body).Decode(&body)
		fmt.Println(body)
		if err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if err = queries.AddUserToDatabase(body); err != nil {
			log.Println("error adding user to database: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			if strings.Contains(err.Error(), "UNIQUE") {
				payload, _ := json.Marshal(models.ErrorMessage{
					Errors: "User already exists.",
				})
				w.Write(payload)
			}
			return
		}

		// if register was a success, then we send 200OK resp

		w.WriteHeader(http.StatusOK)
	})
}

func LoginUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		fmt.Println("login user")
		body := models.UserCredentials{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		userID, err := queries.CheckUserCredentials(body)
		if err != nil {
			log.Println("Invalid creds: ", err.Error())
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		sessionID, _ := helpers.GenerateNewUUID()
		if err = queries.AddSessionToDatabase(userID, sessionID); err != nil {
			log.Println("error adding session to db: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		cookie := http.Cookie{
			Name:     "userLoggedIn",
			Value:    sessionID,
			MaxAge:   3600,
			Path:     "http://localhost:8080", // TODO: path of the frontend?
			SameSite: http.SameSiteNoneMode,
			Secure:   true,
		}
		payload, _ := json.Marshal(struct {
			UserID    string
			Username  string
			SessionID string
		}{userID, body.Username, sessionID})

		http.SetCookie(w, &cookie) // TODO: get it working without sending cookie in payload
		w.WriteHeader(http.StatusOK)
		w.Write(payload)

	})
}

func LogoutUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		cookie, _ := r.Cookie("userLoggedIn")
		if err := queries.DeleteCookieFromDB(cookie); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
		w.WriteHeader(http.StatusOK)
	})
}

func GetAllPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")

		// get user ID from r.context for getting all posts from people who he/she follows
		posts, err := queries.GetAllPostsFromDB()
		if err != nil {
			log.Println("error adding post to db: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(posts)
		w.Write(payload)
		w.WriteHeader(http.StatusOK)
	})
}

func SubmitPost() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")

		var post models.Post
		json.NewDecoder(r.Body).Decode(&post)
		userID, _ := r.Context().Value("userID").(string) //ok -> boolean true if userID string was found in the context
		post.UserID = userID

		post, err := queries.AddPostToDatabase(post) // the response post with timestamp, postID etc
		if err != nil {
			log.Println("error adding post to db: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(post)
		w.Write(payload)
		w.WriteHeader(http.StatusOK)
	})
}

func SubmitComment() http.Handler { // TODO
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		cookie, _ := r.Cookie("userLoggedIn")
		userID, _ := queries.GetUserIDFromSession(cookie.Value)
		fmt.Println(userID)

		// add post to database

		// if ok, return response post with timestamp etc

	})
}

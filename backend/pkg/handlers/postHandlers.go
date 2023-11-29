package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

const CTX_USER = "userID"


// page functions
func GetAllPosts(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// get user ID from r.context for getting all posts from people who he/she follows
		userID, ok := r.Context().Value(CTX_USER).(string)
		if !ok {
			log.Println("error getting user id from request context")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		posts, err := appDB.GetPosts(models.Filter{}, string(userID), 20, 0)
		if err != nil {
			log.Println("error getting posts from db: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		payload, _ := json.Marshal(posts)
		w.Write(payload)
		// not needed: w.WriteHeader(http.StatusOK)
	})
}

func SubmitPost(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var post *models.Post

		json.NewDecoder(r.Body).Decode(post)
		userID, ok := r.Context().Value(CTX_USER).(string) // ok -> boolean true if userID string was found in the context
		if !ok {
			log.Println("error getting user id from request context")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		post.Content.Author.ID = userID
		post, err := appDB.AddPost(post) // the response post with timestamp, postID etc
		if err != nil {
			log.Println("error adding post to db: ", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		payload, _ := json.Marshal(post)
		//not needed w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

func SubmitComment(appDB *sqlite.DBModel) http.Handler { // TODO
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := r.Context().Value(CTX_USER).(string) // ok -> boolean true if userID string was found in the context
		if !ok {
			log.Println("error getting user id from request context")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		fmt.Println(userID)
		// add post to database

		// if ok, return response post with timestamp etc
	})
}

func GetUserPosts(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("get user posts")

		userID, ok := r.Context().Value(CTX_USER).(string) // ok -> boolean true if userID string was found in the context
		if !ok {
			log.Println("error getting user id from request context")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		filter := models.Filter{
			AuthorID: userID,
		}

		posts, err := appDB.GetPosts(filter, userID, 10, 0)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		payload, err := json.Marshal(posts)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		//not needed w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

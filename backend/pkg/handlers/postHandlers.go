package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/queries"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

// page functions
func GetAllPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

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
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

func SubmitComment() http.Handler { // TODO
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, _ := r.Context().Value("userID").(string) //ok -> boolean true if userID string was found in the context
		fmt.Println(userID)
		// add post to database

		// if ok, return response post with timestamp etc

	})
}

func GetUserPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

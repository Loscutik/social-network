package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type post struct {
	PostID   int
	PostBody string
}

type userCredentials struct {
	Username    string
	Password    string
	Email       string
	FirstName   string
	LastName    string
	DateOfBirth string
}

func GetUserPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("get posts")

		response := post{
			0011,
			"jeees"}
		payload, _ := json.Marshal(response)

		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

func RegisterUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("register user")
		body := userCredentials{}
		err := json.NewDecoder(r.Body).Decode(&body)
		fmt.Println(body)
		if err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// add credentials to the database

		// if register was a success, then we send 200OK resp
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.WriteHeader(http.StatusOK)
	})
}

func LoginUser() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("login user")
		body := userCredentials{}
		err := json.NewDecoder(r.Body).Decode(&body)
		if err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Println(body)
		// if user credentials match the ones in db, create uuid v4 sessionID and store it in the db
		// then we send 200OK resp along with the sessionID, which the frontend will store in cookies
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.WriteHeader(http.StatusOK)
	})
}

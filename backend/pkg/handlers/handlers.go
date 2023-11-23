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
		fmt.Println("get posts")

		response := models.Post{
			PostID:   0011,
			PostBody: "jeees",
		}
		payload, _ := json.Marshal(response)

		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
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
		fmt.Println(body) // TODO: remove later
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
			Path:     "http://localhost:8080",
			SameSite: http.SameSiteNoneMode,
			Secure:   true,
		}
		payload, _ := json.Marshal(struct {
			UserID   string
			Username string
		}{userID, body.Username})

		// then we send 200OK resp along with the sessionID, which the frontend will store in cookies
		http.SetCookie(w, &cookie)
		w.WriteHeader(http.StatusOK)
		w.Write(payload)

	})
}

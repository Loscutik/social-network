package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func RegisterUser(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")
		body := models.User{}
		err := json.NewDecoder(r.Body).Decode(&body)
		fmt.Println(body)
		if err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		body.Password, err = helpers.HashPassword(body.Password)
		if err != nil {
			log.Println("error hashing password: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err = appDB.AddUser(&body); err != nil {
			log.Println("error adding user to database: ", err.Error())
			if errors.Is(err, models.ErrUniqueUserName) {
				payload, _ := json.Marshal(models.ErrorMessage{
					Errors: "User already exists.",
				})
				w.WriteHeader(http.StatusBadRequest)
				w.Write(payload)
				return
			}

			if errors.Is(err, models.ErrUniqueUserEmail) {
				payload, _ := json.Marshal(models.ErrorMessage{
					Errors: "User with this already exists.",
				})
				w.WriteHeader(http.StatusBadRequest)
				w.Write(payload)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}
		w.WriteHeader(http.StatusOK) // if register was a success, then we send 200OK resp
	})
}

func LoginUser(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")

		body := models.User{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			log.Println("error unmarshalling: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		user, err := appDB.GetUserByNameOrEmail(body.UserName)
		if err != nil {
			log.Printf("error getting user from DB: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Println(user.Password, body.Password)
		if !helpers.CompareHashToPassword(user.Password, body.Password) { // check password
			log.Println("Invalid creds: ", err.Error())
			w.WriteHeader(http.StatusUnauthorized)
			payload, _ := json.Marshal(models.ErrorMessage{
				Errors: "Invalid credentials.",
			})
			w.Write(payload)
			return
		}

		session, err := appDB.AddUserSession(user.ID)
		if err != nil {
			log.Println("error adding session to db: ", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		cookie := http.Cookie{
			Name:     "userLoggedIn",
			Value:    session.ID,
			MaxAge:   3600,
			Expires:  session.Expired,
			Path:     "http://localhost:8080", // TODO: path of the frontend?
			SameSite: http.SameSiteNoneMode,
			Secure:   true,
		}
		payload, _ := json.Marshal(struct {
			UserID    string
			Username  string
			SessionID string
		}{user.ID, body.UserName, session.ID})

		http.SetCookie(w, &cookie) // TODO: get it working without sending cookie in payload
		// not needed w.WriteHeader(http.StatusOK)
		w.Write(payload)
	})
}

func LogoutUser(appDB *sqlite.DBModel) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		w.Header().Add("Access-Control-Allow-Headers", "*")

		cookie, err := r.Cookie("userLoggedIn")

		if err == nil {
			if err := appDB.DeleteUsersSession(cookie.Value); err != nil {
				log.Printf("Error deleting session: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(""))
	})
}

func GetUserFollowers() {
}

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type post struct {
	PostID   int
	PostBody string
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

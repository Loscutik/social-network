package handlers

import (
	"fmt"
	"net/http"
)

func GetUserPosts() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("get posts")
		w.WriteHeader(http.StatusOK)
	})
}

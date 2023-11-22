package models

import "github.com/gorilla/websocket"

type errorMessage struct {
	Errors string
}

var InvalidCredentials = errorMessage{"Invalid credentials"}
var Unauthorized = errorMessage{"Not logged in"}

type Post struct {
	PostID   int
	PostBody string
}

type UserCredentials struct {
	Username    string
	Password    string
	Email       string
	FirstName   string
	LastName    string
	DateOfBirth string
	UserID      string
}

type Message struct {
	Body        string `json:"body"`
	Sender      string `json:"sender"`
	Recipient   string `json:"recipient"`
	MessageType string `json:"messageType"` // msg, login, logout
}

type Connection struct {
	client   websocket.Conn
	userName string
	userID   string
}

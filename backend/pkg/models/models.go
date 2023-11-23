package models

import "github.com/gorilla/websocket"

type ErrorMessage struct {
	Errors string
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
	MessageID   string
	Body        string `json:"body"`
	SenderID    string `json:"sender"`
	ReceiverID  string `json:"Receiver"`
	MessageType string `json:"messageType"` // msg, login, logout
}

type Connection struct {
	client   websocket.Conn
	userName string
	userID   string
}

type Post struct {
	PostID     string
	UserID     string
	UserName   string
	Title      string
	Body       string
	Categories []string
	Likes      int
	Dislikes   int
	LikedBy    string
	DislikedBy string
	Comments   []Comment
	TimeStamp  string
}

type Comment struct {
	UserName   string
	PostID     string
	CommentID  string
	UserID     string
	Body       string
	Likes      int
	Dislikes   int
	LikedBy    string
	DislikedBy string
	TimeStamp  string
}

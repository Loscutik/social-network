package models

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
}

type Message struct {
    Body       string `json:"body"`
    Sender     string `json:"sender"`
    MessageType string `json:"messageType"` // msg, login, logout
}
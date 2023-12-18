package models

import (
	"errors"
	"time"
)

const (
	POST    = "post"
	COMMENT = "comment"
)

const N_REACTIONS = 2

const (
	DISLIKE UserReactions = iota
	LIKE
)

const (
	PRIVATE_CHAT = iota
	GROUP_CHAT
)

var (
	ErrNoRecords       = errors.New("there is no record in the DB")
	ErrTooManyRecords  = errors.New("there are more than one record")
	ErrUnique          = errors.New("unique constraint failed")
	ErrUniqueUserName  = errors.New("user with the given name already exists")
	ErrUniqueUserEmail = errors.New("user with the given email already exists")
)

type ErrorMessage struct {
	Errors string
}

type User struct {
	ID              string    `json:"id"`
	UserName        string    `json:"userName"`
	Password        string    `json:"password,omitempty"`
	Email           string    `json:"email,omitempty"`
	DateCreate      time.Time `json:"dateCreate,omitempty"`
	DateBirth       time.Time `json:"dateOfBirth,omitempty"`
	Gender          string    `json:"gender,omitempty"`
	FirstName       string    `json:"firstName,omitempty"`
	LastName        string    `json:"lastName,omitempty"`
	SessionUuid     string    `json:"sessionUuid,omitempty"`
	ExpirySession   time.Time `json:"expirySession,omitempty"`
	LastMessageDate string    `json:"lastMessageDate,omitempty"`
}

// type Post struct {
// 	PostID     string
// 	UserID     string
// 	UserName   string
// 	Title      string
// 	Body       string
// 	Categories []string
// 	Likes      int
// 	Dislikes   int
// 	LikedBy    string
// 	DislikedBy string
// 	Comments   []Comment
// 	TimeStamp  string
// }

type Content struct {
	UserID       string        `json:"userID,omitempty"`
	UserName     string        `json:"userName,omitempty"`
	Text         string        `json:"text"`
	DateCreate   time.Time     `json:"dateCreate,omitempty"`
	Likes        []int         `json:"likes,omitempty"` // index 0 keeps number of dislikes, index 1 keeps number of likes
	Images       []string      `json:"-"`
	UserReaction UserReactions `json:"userReaction,omitempty"` //-1 => no reaction
}

type UserReactions int

type Post struct {
	ID               string     `json:"id,omitempty"`
	Theme            string     `json:"theme"`
	Content          Content    `json:"content"`
	Categories       []string   `json:"categories"`
	Comments         []*Comment `json:"comments,omitempty"`
	CommentsQuantity int        `json:"commentsQuantity,omitempty"`
}

type postInData struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

type Comment struct {
	ID      string  `json:"id,omitempty"`
	PostID  string  `json:"postID"`
	Content Content `json:"content"`
}
type UserBase struct {
	UserID   string `json:"userID"`
	UserName string `json:"userName"`
}

type Group struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CreatorID   string     `json:"creator_id"`
	DateCreate  time.Time  `json:"dateCreate"`
	Members     []UserBase `json:"members"`
	Posts       []*Post    `json:"posts"`
}

// type GroupMessage struct {
// 	ID         string    `json:"id"`
// 	Author     *User     `json:"author,omitempty"`
// 	Content    string    `json:"content"`
// 	DateCreate time.Time `json:"dateCreate,omitempty"`
// 	Images     []string  `json:"-"`
// }

type Chat struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Type     int            `json:"type"` // 0 - private,  1 - group
	Messages []*ChatMessage `json:"messages,omitempty"`
}

type ChatMessage struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userID,omitempty"`
	UserName   string    `json:"userName,omitempty"`
	Content    string    `json:"content"`
	DateCreate time.Time `json:"dateCreate,omitempty"`
	Images     []string  `json:"-"`
}

type Filter struct {
	CategoryID       []string `json:"categoryID"`
	AuthorID         string   `json:"authorID"`
	LikedByUserID    string   `json:"likedByUserID"`
	DisLikedByUserID string   `json:"disLikedByUserID"`
}

type Session struct {
	ID      string    `json:"id"`
	Expired time.Time `json:"expired,omitempty"`
}

/*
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
*/
type Migration struct {
	Version int
	Dirty   int
}

/*
checkID must return true if a user with the given ID has to be added to the result of selection from DB
*/
type IdChecker interface {
	CheckID(id string) bool
}

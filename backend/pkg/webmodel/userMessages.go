package webmodel

import (
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

type Post struct {
	Theme      string    `json:"title"`
	Content    string    `json:"body"`
	Categories []string  `json:"categories"`
	DateCreate time.Time `json:"date,omitempty"`
}

func (p *Post) Validate() string {
	if isEmpty(p.Theme) {
		return "Post's theme missing"
	}
	if isEmpty(p.Content) {
		return "Post's text missing"
	}

	// if p.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
	// 	return "Date is too old"
	// }

	return ""
}

type Comment struct {
	PostID     string    `json:"post_id"`
	Content    string    `json:"content"`
	DateCreate time.Time `json:"date,omitempty"`
}

func (c *Comment) Validate() string {
	if isEmpty(c.Content) {
		return "Comment's text missing"
	}

	// if c.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
	// 	return "Date is too old"
	// }
	return ""
}

type ChatMessage struct {
	ID         string    `json:"id,omitempty"`
	UserID     string    `json:"userID,omitempty"` // server uses current user to identify the message's author and chat which the user is writing to
	UserName   string    `json:"userName,omitempty"`
	Content    string    `json:"content"`
	DateCreate time.Time `json:"dateCreate,omitempty"`
	Images     []string  `json:"images,omitempty"`
}

func (m *ChatMessage) Validate() string {
	if m.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
		return "Date is too old"
	}
	if isEmpty(m.Content) {
		return "text is missing"
	}

	return ""
}

type PrivatChat struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	RecipientUserID   string                `json:"recipientUserID"`
	RecipientUserName string                `json:"recipientUserName"`
	Messages          []*models.ChatMessage `json:"message"` // used *models.ChatMessage to avoid copying arrays of messages
}

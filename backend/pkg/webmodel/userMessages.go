package webmodel

import (
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

type Post struct {
	Theme      string    `json:"theme"`
	Content    string    `json:"content"`
	Categories []string  `json:"categories"`
	DateCreate time.Time `json:"date"`
}

func (p *Post) Validate() string {
	if isEmpty(p.Theme) {
		return "Post's theme missing"
	}
	if isEmpty(p.Content) {
		return "Post's text missing"
	}

	if p.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
		return "Date is too old"
	}

	return ""
}

type Comment struct {
	PostID     string    `json:"post_id"`
	Content    string    `json:"content"`
	DateCreate time.Time `json:"date"`
}

func (c *Comment) Validate() string {
	if isEmpty(c.Content) {
		return "Comment's text missing"
	}

	if c.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
		return "Date is too old"
	}
	return ""
}

type ChatMessage struct {
	ID         string    `json:"id,omitempty"`
	Content    string    `json:"content"`
	UserID     string    `json:"userID"`
	UserName   string    `json:"userName"`
	DateCreate time.Time `json:"dateCreate"`
	Images     []string  `json:"-"`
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
	CurrentUserID     string                `json:"currentUserID"`
	CurrentUserName   string                `json:"currentUserName"`
	RecipientUserID   string                `json:"recipientUserID"`
	RecipientUserName string                `json:"recipientUserName"`
	Messages          []*models.ChatMessage `json:"message"` // used *models.ChatMessage to avoid copying arrays of messages
}

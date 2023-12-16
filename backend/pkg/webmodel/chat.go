package webmodel

import (
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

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


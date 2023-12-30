package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Notification struct {
	ID         int
	UserID     string
	FromUserID sql.NullString
	Type       string
	Body       string
	GroupID    sql.NullString
	PostID     sql.NullString
	Read       int
	DateCreate time.Time `json:"dateCreate"`
}

const(
	NOTE_FOLLOW_REQUEST = "follow request"
)

func (n *Notification) String() string {
	if n == nil {
		return "nil"
	}

	return fmt.Sprintf("\nNotification: to user id '%s' type '%s'\n    text: '%s'\n    FromUserID: '%v'\n    GroupID: '%v'\n    PostID:'%v'\n    Created: %s\n isread: %d\n",
		n.UserID, n.Type, n.Body, n.FromUserID, n.GroupID,n.PostID, n.DateCreate, n.Read)
}

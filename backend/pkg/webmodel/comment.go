package webmodel

import (
	"time"
)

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

package webmodel

import (
	"time"
)

type Post struct {
	Theme      string    `json:"title"`
	Content    string    `json:"body"`
	Categories []string  `json:"categories,omitempty"`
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

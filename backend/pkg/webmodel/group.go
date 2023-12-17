package webmodel

import (
	"time"
)

type Group struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DateCreate  time.Time `json:"dateCreate,omitempty"`
}

func (g Group) Validate() string {
	// if g.DateCreate.Before(time.Date(2023, time.September, 1, 0, 0, 0, 0, time.UTC)) {
	// 	return "Date is too old"
	// }

	if isEmpty(g.Title) {
		return "Title is missing"
	}

	if isEmpty(g.Description) {
		return "Description is missing"
	}

	return ""
}

type UserInGroup struct {
	GroupID string `json:"groupId"`
	UserID  string `json:"userId"`
}

func (ug UserInGroup) Validate() string {
	
	if isEmpty(ug.GroupID) {
		return "GroupID is missing"
	}

	if isEmpty(ug.UserID) {
		return "UserID is missing"
	}

	return ""
}

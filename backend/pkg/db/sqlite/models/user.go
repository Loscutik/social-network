package models

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	PUBLIC = iota
	PRIVATE
	CHOSEN // access for chosen users
)

type User struct {
	ID              string     `json:"id"`
	UserName        string     `json:"userName"`
	Password        string     `json:"password,omitempty"`
	Email           string     `json:"email,omitempty"`
	DateCreate      time.Time  `json:"dateCreate,omitempty"`
	DateBirth       time.Time  `json:"dateOfBirth,omitempty"`
	Gender          string     `json:"gender,omitempty"`
	FirstName       string     `json:"firstName,omitempty"`
	LastName        string     `json:"lastName,omitempty"`
	SessionUuid     string     `json:"sessionUuid,omitempty"`
	ExpirySession   time.Time  `json:"expirySession,omitempty"`
	ProfileType     int        `json:"profileType,omitempty"` // 0 - public, 1 - private
	Followers       []UserBase `json:"followers,omitempty"`
	Followings      []UserBase `json:"followings,omitempty"`
	LastMessageDate string     `json:"lastMessageDate,omitempty"`
}

type UserBase struct {
	ID       string `json:"userID"`
	UserName string `json:"userName"`
}

func (u *User) String() string {
	if u == nil {
		return "nil"
	}
	return fmt.Sprintf(`name: %s (id: %s)`, u.UserName, u.ID)
}

func (u *User) StringFull() string {
	if u == nil {
		return "nil"
	}
	return fmt.Sprintf(`user: {
		    id:           %s
		    username:     %s
		    email:        %s
		    password:     %s
		    DataCreate:   %s
		    session: uuid %s
			till:         %v
		    DateBirth:    %s
		    Gender:       %s
		    First Name:   %s
		    Last Name:    %s
			Followers:    %s
			Followings:   %s
			}`,
		u.ID, u.UserName, u.Email, "****", u.DateCreate.String(), u.SessionUuid, u.ExpirySession, u.DateBirth, u.Gender, u.FirstName, u.LastName, u.Followers, u.Followings)
}

func (ub UserBase) String() string {
	return fmt.Sprintf(`%s (id: %s)`, ub.UserName, ub.ID)
}

func (u *User) UnmarshalJSON(data []byte) error {
	type tmpUser User
	var tmp tmpUser
	err := json.Unmarshal(data, &tmp)
	*u = User(tmp)
	return err
}

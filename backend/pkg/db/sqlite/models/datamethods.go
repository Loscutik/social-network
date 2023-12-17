package models

import (
	"encoding/json"
	"fmt"
)

func (f *Filter) IsCheckedCategory(id string) bool {
	for _, c := range f.CategoryID {
		if id == c {
			return true
		}
	}
	return false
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
			}`,
		u.ID, u.UserName, u.Email, "****", u.DateCreate.String(), u.SessionUuid, u.ExpirySession, u.DateBirth, u.Gender, u.FirstName, u.LastName)
}

func (u *User) UnmarshalJSON(data []byte) error {
	type tmpUser User
	var tmp tmpUser
	err := json.Unmarshal(data, &tmp)
	*u = User(tmp)
	return err
}

func (p *Post) String() string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprintf("id: %s | Theme: %s\nContent: \n%s\nCategories: \n%v\nComments(%d): \n%v\n",
		p.ID, p.Theme, p.Content.String(), p.Categories, p.CommentsQuantity, p.Comments)
}

func (p *Post) UnmarshalJSON(data []byte) error {
	var postIn postInData
	err := json.Unmarshal(data, &postIn)
	p.Theme = postIn.Title
	p.Content.Text = postIn.Body
	return err
}

func (c *Content) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("   Author: \n   ID: %v\n   username: %v\n   Text: %s\n   DataCreate: %s | Likes: %#v | UserReaction: %#v\n",
		c.UserID, c.UserName, c.Text, c.DateCreate.String(), c.Likes, c.UserReaction)
}

func (c *Content) UnmarshalJSON(data []byte) error {
	type tmpContent Content
	var tmp tmpContent
	err := json.Unmarshal(data, &tmp)
	*c = Content(tmp)
	return err
}

func (c *Category) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("categ id: %s | name: %s\n", c.ID, c.Name)
}
func (ub UserBase) String() string {
	return fmt.Sprintf(`%s (id: %s)`, ub.UserName, ub.UserID)
}
func (g *Group) String() string {
	if g == nil {
		return "nil"
	}
	members := ""
	for _, m := range g.Members {
		members += fmt.Sprintf("- %s\n", m)
	}

	posts := ""
	for _, p := range g.Posts {
		posts += fmt.Sprintf("%s\n------------------\n", p)
	}

	return fmt.Sprintf("\nGroup: '%s' (id: '%s') -----------\n    Description:'%s'\n    Created:%s by user id:%s\n    Members:\n%s\n    Posts:\n%s",
	 g.Name,g.ID,g.Description, g.DateCreate, g.CreatorID,members, posts)
}

func (m ChatMessage) String() string {
	return fmt.Sprintf("ID:%s\n    Author:    %s (id: %s)\n    Content: %s\n    DataCreate: %s \n",
		m.ID, m.UserName, m.UserID, m.Content, m.DateCreate.String())
}

func (c *Chat) String() string {
	if c == nil {
		return "nil"
	}

	messages := ""
	for _, m := range c.Messages {
		messages += fmt.Sprintf("%s\n--------\n", m)
	}
	return fmt.Sprintf("chat id: %s | name: %s | type: %d  \n   Messages:\n%s\n\n", c.ID, c.Name, c.Type, messages)
}

func (c *Comment) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("comment id: %s | Comment Message: \n%s\n", c.ID, c.Content.String())
}

func (c *Comment) UnmarshalJSON(data []byte) error {
	type tmpComment Comment
	var tmp tmpComment
	err := json.Unmarshal(data, &tmp)
	*c = Comment(tmp)
	return err
}

package controllers

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func createPostsPreview(posts []*models.Post) {
	for _, post := range posts {
		if len(post.Content.Text) < POST_PREVIEW_LENGTH {
			continue
		}
		for i := POST_PREVIEW_LENGTH - 10; i < len(post.Content.Text); i++ { // find first space after 440 char
			if string(post.Content.Text[i]) == " " {
				post.Content.Text = post.Content.Text[0:i] + "..."
				break
			}
		}
	}
}

func ReplyFullPostAndComments(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid postID '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(postID) {
		return nil, currConnection.BadRequestHelper(app, message, "postID is empty")
	}

	post, err := getPost(app, currConnection, postID, message)
	if err != nil {
		return nil, err
	}
	return post, nil
}

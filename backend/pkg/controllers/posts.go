package controllers

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyPosts(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	offset, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	posts, err := app.DBModel.GetPostsNoGroup(currConnection.Session.User.ID, POSTS_ON_POSTSVIEW, offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

func ReplyDeletePost(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(postID) {
		return nil, currConnection.BadRequestHelper(app, message, "postID is empty")
	}

	err = app.DBModel.DeletePost(postID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "delete posts from DB failed", err)
	}

	return postID, nil
}

func ReplyPostsInGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postsInGroupPortion, err := parse.PayloadToPostsInGroupPortion(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	errmessage := postsInGroupPortion.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	posts, err := app.DBModel.GetPostsInGroup(postsInGroupPortion.GroupID, currConnection.Session.User.ID, POSTS_ON_POSTSVIEW, postsInGroupPortion.Offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

func ReplyUserPostsPortion(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postsInGroupPortion, err := parse.PayloadToPostsInGroupPortion(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	errmessage := postsInGroupPortion.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	posts, err := app.DBModel.GetPostsInGroup(postsInGroupPortion.GroupID, currConnection.Session.User.ID, POSTS_ON_POSTSVIEW, postsInGroupPortion.Offset)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

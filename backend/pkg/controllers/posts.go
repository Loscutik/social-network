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
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	posts, err := app.DBModel.GetPostsNoGroup(currConnection.Session.User.ID, webmodel.POSTS_ON_POSTSVIEW, offset)
	if err != nil {
		return nil, currConnection.WSError(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

func ReplyDeletePost(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(postID) {
		return nil, currConnection.WSBadRequest(app, message, "postID is empty")
	}

	err = app.DBModel.DeletePost(postID)
	if err != nil {
		return nil, currConnection.WSError(app, "delete posts from DB failed", err)
	}

	return postID, nil
}

func ReplyPostsInGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	postsInGroupPortion, err := parse.PayloadToPostsInGroupPortion(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	errmessage := postsInGroupPortion.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	posts, err := app.DBModel.GetPostsInGroup(postsInGroupPortion.GroupID, currConnection.Session.User.ID, webmodel.POSTS_ON_POSTSVIEW, postsInGroupPortion.Offset)
	if err != nil {
		return nil, currConnection.WSError(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

func ReplyUserPostsPortion(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userPostsPortion, err := parse.PayloadToUserPostsPortion(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	errmessage := userPostsPortion.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	posts, err := app.DBModel.GetUserPosts(userPostsPortion.UserID, currConnection.Session.User.ID, webmodel.POSTS_ON_POSTSVIEW, userPostsPortion.Offset)
	if err != nil {
		return nil, currConnection.WSError(app, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}

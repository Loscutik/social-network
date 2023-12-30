package controllers

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyUserFollowers(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	}

	followers, err := app.DBModel.GetFollowers(userID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of followers from DB failed", err)
	}

	return followers, nil
}

func ReplyUserFollowing(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	}

	followings, err := app.DBModel.GetFollowing(userID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of followings from DB failed", err)
	}

	return followings, nil
}

func ReplyFollowUser(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	users, err := parse.PayloadToFollows(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}
	// skip some error checks for time saving TODO
	/* if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	} */

	followStatus, err := app.DBModel.AddFollowing(users.FollowerID, users.FollowingID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of followings from DB failed", err)
	}

	return followStatus, nil
}

func ReplyGetFollowStatus(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	users, err := parse.PayloadToFollows(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	followStatus, err := app.DBModel.GetFollowStatus(users.FollowingID, users.FollowerID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of followings from DB failed", err)
	}

	return followStatus, nil
}

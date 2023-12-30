package controllers

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyUserFollowers(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.WSBadRequest(app, message, "userID is empty")
	}

	followers, err := app.DBModel.GetFollowers(userID)
	if err != nil {
		return nil, currConnection.WSError(app, "getting list of followers from DB failed", err)
	}

	return followers, nil
}

func ReplyUserFollowing(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.WSBadRequest(app, message, "userID is empty")
	}

	followings, err := app.DBModel.GetFollowing(userID)
	if err != nil {
		return nil, currConnection.WSError(app, "getting list of followings from DB failed", err)
	}

	return followings, nil
}

func ReplyFollowUser(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	var followStatus string
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.WSBadRequest(app, message, "userID is empty")
	}

	user, err := app.DBModel.GetUserByID(userID)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("getting user (id'%s')from DB  failed", userID), err)
	}

	if user.ProfileType == models.PRIVATE {
		followStatus = "requested"
		err = app.DBModel.AddFollowing(currConnection.Session.User.ID, userID, followStatus)
		if err != nil {
			return nil, currConnection.WSError(app, "insert following to DB failed", err)
		}
		note, err := createNotificationFromUser(app, userID, currConnection.Session.User.ID,
			models.NOTE_FOLLOW_REQUEST, fmt.Sprintf("%s wants to follow you", currConnection.Session.User.UserName))
		if err != nil {
			return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", userID), err)
		}
		currConnection.SendMessageToUser(app, userID, webmodel.NewNotification, note)

		return followStatus, nil
	}

	followStatus = "following"
	err = app.DBModel.AddFollowing(currConnection.Session.User.ID, userID, followStatus)
	if err != nil {
		return nil, currConnection.WSError(app, "insert following to DB failed", err)
	}
	
	return followStatus, nil
}

func ReplyGetFollowStatus(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.WSBadRequest(app, message, "userID is empty")
	}

	followStatus, err := app.DBModel.GetFollowStatus(userID, currConnection.Session.User.ID)
	if err != nil {
		return nil, currConnection.WSError(app, "getting list of followings from DB failed", err)
	}
	return followStatus, nil
}

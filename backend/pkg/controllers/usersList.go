package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wshub"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

/*
sends the list of online users to the current user
and the current user's online status to the other users
*/
func SendOnlineUsers(app *application.Application, currConnection *wsconnection.UsersConnection) error {
	onlineUsers := app.Hub.GetOnlineUsers()

	err := sendOnlineUsersToCurrentUser(app, currConnection, onlineUsers)
	if err != nil && !errors.Is(err, webmodel.ErrWarning) {
		return currConnection.WSError(app, fmt.Sprintf("send list of online users to the user %s faild", currConnection.Session.User), err)
	}

	// send the new online user to the them followers/ings

	err = SendUserStatusToUsers(app, webmodel.UserOnline)(app,currConnection,webmodel.WSMessage{})
	if err != nil {
		return errors.Join(webmodel.ErrWarning, err)
	}

	return nil
}

/*
sends list of online users
*/
func sendOnlineUsersToCurrentUser(app *application.Application, currConnection *wsconnection.UsersConnection, onlineUsers wshub.MapID) error {
	users, err := app.DBModel.GetFilteredFollowsOrderedByMessagesToGivenUser(onlineUsers, currConnection.Session.User.ID)
	if err != nil {
		return currConnection.WSError(app, "get the users from DB failed", err)
	}

	_, err = currConnection.SendSuccessMessage(app, webmodel.OnlineUsers, users)
	return err
}

/*
sends current user's status (on/offline) to their follows
*/
func SendUserStatusToUsers(app *application.Application, statusType string) wsconnection.FuncReplier {
	return func(app *application.Application, currConnection *wsconnection.UsersConnection, wsMessage webmodel.WSMessage) error{

		currentUser := models.UserBase{ID: currConnection.Session.User.ID, UserName: currConnection.Session.User.UserName}
		
		users, err := app.DBModel.GetFollows(currConnection.Session.User.ID)
		if err != nil {
			return currConnection.WSError(app, "getFollows from DB failed", err)
		}
		
		usersID := make([]string, len(users))
		for i, user := range users {
			usersID[i] = user.ID
		}
		
		_, _, err = currConnection.SendMessageToUsers(app, usersID, statusType, currentUser)
		if err != nil {
			return currConnection.WSError(app, "SendMessageToUsers failed", err)
		}
		return nil
	}
}
func SendUserStatusToChatMembers(app *application.Application, statusType string) wsconnection.FuncReplier {
	return func(app *application.Application, currConnection *wsconnection.UsersConnection, wsMessage webmodel.WSMessage) error{

		currentUser := models.UserBase{ID: currConnection.Session.User.ID, UserName: currConnection.Session.User.UserName}
		
		_, _, err := currConnection.SendMessageToClientRoom(app, statusType, currentUser)
		if err != nil {
			return currConnection.WSError(app, "SendMessageToClientRoom failed", err)
		}
		return nil
	}
}


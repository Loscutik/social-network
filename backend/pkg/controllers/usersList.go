package controllers

import (
	"encoding/json"
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

/*
sends list of online users
*/
func sendOnlineUsersToCurrentUser(app *application.Application, currConnection *wsconnection.UsersConnection, onlineUsers chat.MapID) error {
	users, err := app.DBModel.GetFilteredUsersOrderedByMessagesToGivenUser(onlineUsers, currConnection.Session.User.ID)
	if err != nil {
		return currConnection.ErrHelper(app, "get the users from DB failed", err)
	}

	return currConnection.SendSuccessMessage(app, webmodel.OnlineUsers, users)
}

/*
sends current user to the given client's user
with the date of the last message sent from the current user to the client's user
*/
func sendNewOnlineUserToClient(app *application.Application, currConnection *wsconnection.UsersConnection, recipient *chat.Client) error {
	user := webmodel.UserOnline{ID: currConnection.Session.User.ID, UserName: currConnection.Session.User.UserName}

	date, err := app.DBModel.GetLastMessageDateFromUserToRecipient(currConnection.Session.User.ID, recipient.UserID)
	if err != nil && !errors.Is(err, models.ErrNoRecords) {
		return currConnection.ErrHelper(app, fmt.Sprintf("failed get from DB the date of the last message from '%s' to '%s'", currConnection.Session.User.UserName, recipient.UserName), err)
	}
	if err == nil {
		user.LastMessageDate = date
	} else { // if errors.Is(err, models.ErrNoRecords)
		user.LastMessageDate = ""
	}

	err = sendMessageToOtherClient(app, currConnection, recipient, webmodel.NewOnlineUser, user)
	if err != nil {
		return err
	}

	return nil
}

/*
sends the list of online users to the current user
and the current user's online status to the other users
*/
func SendOnlineUsers(app *application.Application, currConnection *wsconnection.UsersConnection) error {
	onlineUsers := app.Hub.GetOnlineUsers()

	err := sendOnlineUsersToCurrentUser(app, currConnection, onlineUsers)
	if err != nil && !errors.Is(err, webmodel.ErrWarning) {
		return currConnection.ErrHelper(app, fmt.Sprintf("send list of online users to the user %s faild", currConnection.Session.User), err)
	}

	// send the new online user to the other users
	var errs error

	for userID, client := range onlineUsers {
		if userID != currConnection.Session.User.ID {
			err = sendNewOnlineUserToClient(app, currConnection, client)
			if err != nil {
				errs = errors.Join(errs, currConnection.ErrHelper(app, fmt.Sprintf("send new online user to the client %s faild\n", client), err))
			}
		}
	}
	if errs != nil {
		return errors.Join(webmodel.ErrWarning, errs)
	}

	return nil
}

/*
sends online status of the user (userOff) to the all online users.
*/
func SendOfflineUserToUsers(app *application.Application, currConnection *wsconnection.UsersConnection, userOffID, userOffUserName string) error {
	onlineUsers := app.Hub.GetOnlineUsers()

	var errs error
	userOff := webmodel.UserRes{
		ID:       userOffID,
		UserName: userOffUserName,
	}

	for _, client := range onlineUsers {
		err := sendMessageToOtherClient(app, currConnection, client, webmodel.OfflineUser, userOff)
		if err != nil {
			errs = errors.Join(errs, currConnection.ErrMarshalJSON(app, err))
		}
	}
	if errs != nil {
		return errors.Join(webmodel.ErrWarning, errs)
	}

	return nil
}

func sendMessageToOtherClient(app *application.Application, currConnection *wsconnection.UsersConnection, recipient *chat.Client, messageType string, data any) error {
	message, err := webmodel.CreateMessage(messageType, "success", data)
	if err != nil {
		return currConnection.ErrCreateMessage(app, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return currConnection.ErrMarshalJSON(app, err)
	}

	recipient.WriteMessage(wsMessage)
	return nil
}

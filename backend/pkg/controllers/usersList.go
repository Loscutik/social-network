package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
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
		return currConnection.ErrHelper(app, fmt.Sprintf("send list of online users to the user %s faild", currConnection.Session.User), err)
	}

	// send the new online user to the other users
	var errs error

	for userID, client := range onlineUsers {
		if userID != currConnection.Session.User.ID {
			err = sendNewOnlineUserToClients(app, currConnection, client)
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
sends list of online users
*/
func sendOnlineUsersToCurrentUser(app *application.Application, currConnection *wsconnection.UsersConnection, onlineUsers chat.MapID) error {
	users, err := app.DBModel.GetFilteredUsersOrderedByMessagesToGivenUser(onlineUsers, currConnection.Session.User.ID) //TODO: change it to followers/ingest
	if err != nil {
		return currConnection.ErrHelper(app, "get the users from DB failed", err)
	}

	return currConnection.SendSuccessMessage(app, webmodel.OnlineUsers, users)
}

/*
sends current user to the given client's user
with the date of the last message sent from the current user to the client's user
*/
func sendNewOnlineUserToClients(app *application.Application, currConnection *wsconnection.UsersConnection) error {
	user := webmodel.UserOnline{ID: currConnection.Session.User.ID, UserName: currConnection.Session.User.UserName}

	err = currConnection.SendMessageToOtherClient(app, recipient, webmodel.NewOnlineUser, user)
	if err != nil {
		return err
	}

	return nil
}

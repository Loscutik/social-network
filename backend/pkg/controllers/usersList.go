package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wshub"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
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

	err = sendNewOnlineUserToClients(app, currConnection)
	if err != nil {
		return errors.Join(webmodel.ErrWarning, err)
	}

	return nil
}

/*
sends list of online users
*/
func sendOnlineUsersToCurrentUser(app *application.Application, currConnection *wsconnection.UsersConnection, onlineUsers wshub.MapID) error {
	users, err := app.DBModel.GetFilteredUsersOrderedByMessagesToGivenUser(onlineUsers, currConnection.Session.User.ID) // TODO: change it to followers/ingest
	if err != nil {
		return currConnection.WSError(app, "get the users from DB failed", err)
	}

	return currConnection.SendSuccessMessage(app, webmodel.OnlineUsers, users)
}

/*
sends current user to the given client's user
with the date of the last message sent from the current user to the client's user
*/
func sendNewOnlineUserToClients(app *application.Application, currConnection *wsconnection.UsersConnection) error {
	user := webmodel.UserOnline{ID: currConnection.Session.User.ID, UserName: currConnection.Session.User.UserName}

	wsMessage, err := webmodel.CreateJSONMessage(webmodel.NewOnlineUser, "success", user)
	if err != nil {
		return currConnection.WSErrCreateMessage(app, err)
	}

	users, err := app.DBModel.GetFollows(currConnection.Session.User.ID)
	if err != nil {
		return currConnection.WSError(app, "getFollows from DB failed", err)
	}
	usersID := make([]string, len(users))
	for i, u := range users {
		usersID[i] = u.ID
	}

	app.Hub.SendMessageToUsers(wsMessage, usersID)

	return nil
}

func ReplySearchUsersNotInGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	searchQuery, err := parse.PayloadToGroupUser(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("ReplySearchUsersNotInGroup: Invalid payload for GroupUser  '%s'", message.Payload), err)
	}

	errmessage := searchQuery.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	results, err := app.DBModel.GetUsersByPartialNameNotInGroup(searchQuery.User, searchQuery.GroupID)
	if err != nil {
		return nil, currConnection.WSError(app, "ReplySearchUsersNotInGroup: Failed to get search data from database", err)
	}
	
	return results, nil
}

func ReplyGetChatList(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {

	results, err := app.DBModel.GetFollows(currConnection.Session.User.ID)
	if err != nil {
		return nil, currConnection.WSError(app, "ReplySearchUsersNotInGroup: Failed to get search data from database", err)
	}
	
	return results, nil
}

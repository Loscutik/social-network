package controllers

import (
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyCreateGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupData, err := parse.PayloadToGroup(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for a new group: %s", message.Payload), err)
	}

	errmessage := groupData.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	groupData.DateCreate = time.Now() // TODO get date from FrontEnd
	id, err := saveGroupToDB(app, currConnection, message, groupData)
	if err != nil {
		return nil, err
	}

	group := models.Group{
		ID:          id,
		Name:        groupData.Title,
		Description: groupData.Description,
		CreatorID:   currConnection.Session.User.ID,
		DateCreate:  groupData.DateCreate,
		Members: []models.UserBase{
			*currConnection.Session.User,
		},
		Posts: nil,
	}

	return group, nil
}

/*  sends the list of the group's members */
func ReplyGroupMembers(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for groupID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	}

	members, err := app.DBModel.GetListOfMembers(groupID)
	if err != nil {
		return nil, currConnection.WSError(app, "getting list of members from DB failed", err)
	}

	return members, nil
}

/* sends the list of groups which the current user belongs to */
func ReplyUserGroups(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}
	if webmodel.IsEmpty(userID) {
		return nil, currConnection.WSBadRequest(app, message, "userID is empty")
	}
	groups, err := app.DBModel.GetListOfUserGroups(userID) // get list of groups
	if err != nil {
		return nil, currConnection.WSError(app, "getting list of members from DB failed", err)
	}

	return groups, nil
}

func ReplyRequestToJoinToGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for groupID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	}

	group, err := app.DBModel.GetGroupByID(groupID)
	if err != nil {
		return nil, currConnection.WSBadRequest(app, message, fmt.Sprintf("no group with id '%s'", groupID))
	}

	note, err := createNotificationForGroup(app,
		group.CreatorID,
		currConnection.Session.User.ID,
		webmodel.NOTE_JOIN_GROUP_REQUEST,
		fmt.Sprintf("user' %s' wants to join group '%s'", currConnection.Session.User.UserName, group.Name),
		groupID,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", group.CreatorID), err)
	}

	err = currConnection.SendMessageToUser(app, group.CreatorID, webmodel.NewNotification, note)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", group.CreatorID), err)
	}

	return "requested", nil
}

func ReplyInviteToGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userGroup, err := parse.PayloadToGroupUser(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	errmessage := userGroup.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage)
	}

	group, err := app.DBModel.GetGroupByID(userGroup.GroupID)
	if err != nil {
		return nil, currConnection.WSBadRequest(app, message, fmt.Sprintf("no group with id '%s'", userGroup.GroupID))
	}

	note, err := createNotificationForGroup(app,
		userGroup.User,
		currConnection.Session.User.ID,
		webmodel.NOTE_INVITE_TO_GROUP,
		fmt.Sprintf("user' %s' invites you to join group '%s'", currConnection.Session.User.UserName, group.Name),
		group.ID,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", userGroup), err)
	}

	err = currConnection.SendMessageToUser(app, userGroup.User, webmodel.NewNotification, note)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", userGroup.User), err)
	}

	return "invited", nil
}

func ReplyAcceptRequestToJoinGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	note, err :=  handleJoinGroupNotification(app, currConnection, message,webmodel.NOTE_JOIN_GROUP_REQUEST )
	if err != nil {
		return nil, err // handleJoinGroupNotification sends errors to wsconnection
	}

	err = app.DBModel.AddUserToGroup(note.GroupID.String, note.FromUserID.String)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("user (id '%s') to group (id '%s')", note.FromUserID.String, note.GroupID.String), err)
	}

	newNote, err := createNotificationForGroup(app,
		note.FromUserID.String,
		currConnection.Session.User.ID,
		webmodel.NOTE_JOIN_GROUP_REQUEST_ACCEPTED,
		"your request to join a group has been accepted",
		note.GroupID.String,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", note.FromUserID.String), err)
	}

	err = currConnection.SendMessageToUser(app, note.FromUserID.String, webmodel.NewNotification, newNote)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", note.FromUserID.String), err)
	}

	return "accepted", nil
}

func ReplyDeclineRequestToJoinGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	note, err :=  handleJoinGroupNotification(app, currConnection, message,webmodel.NOTE_JOIN_GROUP_REQUEST )
	if err != nil {
		return nil, err // handleJoinGroupNotification sends errors to wsconnection
	}

	newNote, err := createNotificationForGroup(app,
		note.FromUserID.String,
		currConnection.Session.User.ID,
		webmodel.NOTE_JOIN_GROUP_REQUEST_DECLINED,
		"your request to join a group has been declined",
		note.GroupID.String,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", note.FromUserID.String), err)
	}

	err = currConnection.SendMessageToUser(app, note.FromUserID.String, webmodel.NewNotification, newNote)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", note.FromUserID.String), err)
	}

	return "declined", nil
}

func ReplyAcceptInvitationToGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	note, err :=  handleJoinGroupNotification(app, currConnection, message,webmodel.NOTE_INVITE_TO_GROUP )
	if err != nil {
		return nil, err // handleJoinGroupNotification sends errors to wsconnection
	}

	err = app.DBModel.AddUserToGroup(note.GroupID.String, note.UserID)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("user (id '%s') to group (id '%s')", note.UserID, note.GroupID.String), err)
	}

	newNote, err := createNotificationForGroup(app,
		note.FromUserID.String,
		currConnection.Session.User.ID,
		webmodel.NOTE_INVITE_TO_GROUP_ACCEPTED,
		"user has accepted the invitation to join a group",
		note.GroupID.String,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", note.FromUserID.String), err)
	}

	err = currConnection.SendMessageToUser(app, note.FromUserID.String, webmodel.NewNotification, newNote)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", note.FromUserID.String), err)
	}

	return "accepted", nil
}

func ReplyDeclineInvitationToGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	note, err :=  handleJoinGroupNotification(app, currConnection, message,webmodel.NOTE_INVITE_TO_GROUP )
	if err != nil {
		return nil, err // handleJoinGroupNotification sends errors to wsconnection
	}

	newNote, err := createNotificationForGroup(app,
		note.FromUserID.String,
		currConnection.Session.User.ID,
		webmodel.NOTE_INVITE_TO_GROUP_REJECTED,
		"user has rejected the invitation to join a group",
		note.GroupID.String,
	)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", note.FromUserID.String), err)
	}

	err = currConnection.SendMessageToUser(app, note.FromUserID.String, webmodel.NewNotification, newNote)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", note.FromUserID.String), err)
	}

	return "declined", nil
}

func handleJoinGroupNotification (app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage, noteType string) (*models.Notification, error) {
	notificationID, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for notificationID: %s", message.Payload), err)
	}

	if notificationID < 1 {
		return nil, currConnection.WSBadRequest(app, message, "wrong notificationID")
	}
	note, err := app.DBModel.GetNotificationByID(notificationID)
	if err != nil {
		return nil, handleErrGetFromDBByID(app, currConnection, message, "notification", fmt.Sprintf("%d", notificationID), err)
	}

	if note.Type != noteType || !note.GroupID.Valid || !note.FromUserID.Valid || note.Read != 0{
		return nil, currConnection.WSError(app, fmt.Sprintf("invalide notification for '%s', got '%s'",noteType, note), err)
	}

	err = app.DBModel.MarkNotificationRead(notificationID)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("mark notification (id '%d') as read failed", notificationID), err)
	}

	return note, nil
}

/* saves new group in DB and returns its ID */
func saveGroupToDB(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage, groupData webmodel.Group) (string, error) {
	var err error
	id, err := app.DBModel.CreateGroup(groupData.Title, groupData.Description, currConnection.Session.User.ID, groupData.DateCreate)
	if err != nil {
		return "", handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("a new group '%s' created by userID '%s'", groupData.Title, currConnection.Session.User.ID), err)
	}

	app.InfoLog.Printf("New Group '%s' is created. id: '%s'", groupData.Title, id)
	return id, nil
}

func ReplyGetGroupProfile(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for a new group: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	}

	group, err := app.DBModel.GetGroupByID(groupID)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Could not get group from db with id: %s", message.Payload), err)
	}

	return group, nil
}

func ReplyLeaveGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for a new group: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	}

	err = app.DBModel.DeletUserFromGroup(groupID, currConnection.Client.UserID)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Could not get group from db with id: %s", message.Payload), err)
	}
	return "", nil
}

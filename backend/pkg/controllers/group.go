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
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for a new group: %s", message.Payload), err)
	}

	errmessage := groupData.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	groupData.DateCreate = time.Now() //TODO get date from FrontEnd
	id, err := saveGroupToDB(app, currConnection, message, groupData)
	if err != nil {
		return nil, err
	}

	group := models.Group{
		ID: id,
		Name: groupData.Title,
		Description: groupData.Description,
		CreatorID: currConnection.Session.User.ID ,
		DateCreate: groupData.DateCreate,
		Members: []models.UserBase{
			*currConnection.Session.User,
		},
		Posts: nil,

	}

	return group, nil // TODO: perhaps return group struct instead
}

func ReplyAddUserToGroup(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userGroup, err := parse.PayloadToUserInGroup(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}

	errmessage := userGroup.Validate()
	if errmessage != "" {
		return nil, currConnection.BadRequestHelper(app, message, errmessage)
	}

	err = app.DBModel.AddUserToGroup(userGroup.GroupID, userGroup.UserID)
	if err != nil {
		return nil, handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("user (id '%s') to group (id '%s')", userGroup.UserID, userGroup.GroupID), err)
	}

	return models.UserBase{ID: userGroup.UserID, UserName: userGroup.UserName}, nil // TODO: perhaps return group members instead
}

func ReplyGroupMembers(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for groupID: %s", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.BadRequestHelper(app, message, "groupID is empty")
	}

	members, err := app.DBModel.GetListOfMembers(groupID)
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of members from DB failed", err)
	}

	return members, nil
}

func ReplyUserGroups(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid payload for userID: %s", message.Payload), err)
	}
	if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	}
	groups, err := app.DBModel.GetListOfUserGroups(userID) // get list of groups
	if err != nil {
		return nil, currConnection.ErrHelper(app, "getting list of members from DB failed", err)
	}

	return groups, nil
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

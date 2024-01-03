package controllers

import (
	"database/sql"
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

func deleteNotification(app *application.Application, forUserID, fromUserID, noteType, body string) (*models.Notification, error) {
	note := &models.Notification{
		UserID:     forUserID,
		Type:       noteType,
		Body:       body,
		FromUserID: sql.NullString{String: fromUserID, Valid: true},
		Read:       0,
		DateCreate: time.Now(),
	}

	id, err := app.DBModel.AddNotification(note)
	if err != nil {
		return nil, fmt.Errorf("createNotificationFromUser: creating notification for user (id'%s') failed", forUserID)
	}

	note.ID = id

	app.InfoLog.Printf("create a notification '%s' from user (id'%s') for user (id'%s')", noteType, fromUserID, forUserID)
	return note, nil
}

func createNotificationFromUser(app *application.Application, forUserID, fromUserID, noteType, body string) (*models.Notification, error) {
	note := &models.Notification{
		UserID:     forUserID,
		Type:       noteType,
		Body:       body,
		FromUserID: sql.NullString{String: fromUserID, Valid: true},
		Read:       0,
		DateCreate: time.Now(),
	}

	id, err := app.DBModel.AddNotification(note)
	if err != nil {
		return nil, fmt.Errorf("createNotificationFromUser: creating notification for user (id'%s') failed", forUserID)
	}

	note.ID = id

	app.InfoLog.Printf("create a notification '%s' from user (id'%s') for user (id'%s')", noteType, fromUserID, forUserID)
	return note, nil
}

func createNotificationForGroup(app *application.Application, forUserID, fromUserID, noteType, body, groupID string) (*models.Notification, error) {
	note := &models.Notification{
		UserID:     forUserID,
		Type:       noteType,
		Body:       body,
		FromUserID: sql.NullString{String: fromUserID, Valid: true},
		GroupID:    sql.NullString{String: groupID, Valid: true},
		Read:       0,
		DateCreate: time.Now(),
	}

	id, err := app.DBModel.AddNotification(note)
	if err != nil {
		return nil, fmt.Errorf("createNotificationFromUser: creating notification for user (id'%s') failed", forUserID)
	}

	note.ID = id

	app.InfoLog.Printf("create a notification '%s' for user (id'%s')", noteType, forUserID)
	return note, nil
}

func ReplyGetNotificationByType(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	// groupID, err := parse.PayloadToString(message.Payload)
	// if err != nil {
	// 	return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for groupID: %s", message.Payload), err)
	// }

	// if webmodel.IsEmpty(groupID) {
	// 	return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	// }

	// group, err:=app.DBModel.GetGroupByID(groupID)
	// if err != nil {
	// 	return nil, currConnection.WSBadRequest(app, message, fmt.Sprintf("no group with id '%s'", groupID))
	// }

	// note, err := createNotificationForGroup(app,
	// 	group.CreatorID,
	// 	currConnection.Session.User.ID,
	// 	webmodel.NOTE_JOIN_GROUP_REQUEST,
	// 	fmt.Sprintf("user' %s' wants to join group '%s'", currConnection.Session.User.UserName, group.Name),
	// 	groupID,
	// )
	// if err != nil {
	// 	return nil, currConnection.WSError(app, fmt.Sprintf("creating notification for user (id'%s') failed", group.CreatorID), err)
	// }

	// err = currConnection.SendMessageToUser(app, group.CreatorID, webmodel.NewNotification, note)
	// if err != nil {
	// 	return nil, currConnection.WSError(app, fmt.Sprintf("sending notification to user (id'%s') failed", group.CreatorID), err)
	// }

	return "requested", nil
}

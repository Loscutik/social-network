package controllers

import (
	"database/sql"
	"fmt"
	"time"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
)

func createNotificationFromUser(app *application.Application, toUserID, fromUserID, noteType, body string) (*models.Notification, error) {
	note := &models.Notification{
		UserID:     toUserID,
		Type:       noteType,
		Body:       body,
		FromUserID: sql.NullString{String: fromUserID, Valid: true},
		Read:       0,
		DateCreate: time.Now(),
	}

	id, err := app.DBModel.AddNotification(note)
	if err != nil {
		return nil, fmt.Errorf("createNotificationFromUser: creating notification for user (id'%s') failed", toUserID)
	}

	note.ID = id
	return note, nil
}

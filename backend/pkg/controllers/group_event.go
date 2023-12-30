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

func ReplyCreateGroupEvent(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	eventData, err := parse.PayloadToGroupEvent(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid payload for a new group: %s", message.Payload), err)
	}

	errmessage := eventData.Validate()
	if errmessage != "" {
		return nil, currConnection.WSBadRequest(app, message, errmessage) // TODO test error messages
	}

	event:= createEventFromWebModelEvent(currConnection, eventData)
	
	id, err := app.DBModel.CreateEvent(event)
	if err==models.ErrNoRecords{
		return nil, currConnection.WSBadRequest(app, message, fmt.Sprintf("can not create event: no group '%s' or  user '%s' ", event.GroupID, event.CreatorID))
	}
	if err != nil {
		return "", handleErrAddToDB(app, currConnection, message,
			fmt.Sprintf("a new group '%s' created by userID '%s'", eventData.Title, currConnection.Session.User.ID), err)
	}

	app.InfoLog.Printf("New Event '%s' is created. id: '%s'", eventData.Title, id)

	event.ID = id

	return event, nil
}

func createEventFromWebModelEvent(currConnection *wsconnection.UsersConnection, eventData webmodel.Event) models.Event {
	return models.Event{
		Title:       eventData.Title,
		Description: eventData.Description,
		GroupID: eventData.GroupID,
		CreatorID:   currConnection.Session.User.ID,
		DateEvent:  eventData.DateEvent,
		DateCreate:  time.Now(),
	}
}

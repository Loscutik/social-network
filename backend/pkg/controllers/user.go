package controllers

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyUserProfile(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid userID '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	}

	user, err := app.DBModel.GetUserByID(userID)
	fmt.Printf("user: %s\n", user.StringFull())
	if errors.Is(err, models.ErrNoRecords) {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a user with id '%s'", userID))
	}
	if err != nil {
		return nil, currConnection.ErrHelper(app, "get user from DB failed", err)
	}
	if user == nil {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a user with id '%s'", userID))
	}
	return user, nil
}

func ReplyGetUserProfile(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	userID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.ErrHelper(app, fmt.Sprintf("Invalid userID '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(userID) {
		return nil, currConnection.BadRequestHelper(app, message, "userID is empty")
	}

	user, err := app.DBModel.GetUserByID(userID)
	if errors.Is(err, models.ErrNoRecords) {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a user with id '%s'", userID))
	}
	if err != nil {
		return nil, currConnection.ErrHelper(app, "get user from DB failed", err)
	}
	if user == nil {
		return nil, currConnection.BadRequestHelper(app, message, fmt.Sprintf("cannot find a user with id '%s'", userID))
	}
	return user, nil
}

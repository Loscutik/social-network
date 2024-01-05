package controllers

import (
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite/models"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel/parse"
)

func ReplyVerifyGroupView(app *application.Application, currConnection *wsconnection.UsersConnection, message webmodel.WSMessage) (any, error) {
	groupID, err := parse.PayloadToString(message.Payload)
	if err != nil {
		return nil, currConnection.WSError(app, fmt.Sprintf("Invalid groupID '%s'", message.Payload), err)
	}

	if webmodel.IsEmpty(groupID) {
		return nil, currConnection.WSBadRequest(app, message, "groupID is empty")
	}
	userID := currConnection.Session.User.ID

	_, err = app.DBModel.GetGroupMembersID(groupID, userID)
	if err != nil {
		if err == models.ErrNoRecords {
			return false, models.ErrAddConstaints
		}
		return false, err
	}
	return true, nil
}

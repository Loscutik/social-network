package wsconnection

import (
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wshub"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

type Replier interface {
	SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error
}

type (
	FuncReplyCreator func(*application.Application, *UsersConnection, webmodel.WSMessage) (any, error)
	FuncReplier      func(*application.Application, *UsersConnection, webmodel.WSMessage) error
)

var Repliers map[string]Replier

func (fRC FuncReplyCreator) SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error {
	replyData, err := fRC(app, currConnection, wsMessage)
	if err != nil {
		return err
	}

	return currConnection.SendReply(app, wsMessage, replyData)
}

func (fR FuncReplier) SendReply(app *application.Application, currConnection *UsersConnection, wsMessage webmodel.WSMessage) error {
	return fR(app, currConnection, wsMessage)
}

type UsersConnection struct {
	Session *session.Session
	Client  *wshub.Client
}

/*
checks the session status, changes it if necessary. Returns nil only if the session has Loggedin status,
otherwise sends an error message to the websocket connection ('conn') and returns an error
*/
func (uc *UsersConnection) CheckLoggedStatus(app *application.Application, requestMessage webmodel.WSMessage) error {
	_, err := uc.Session.Tidy(app)
	if err != nil {
		return uc.WSError(app, "invalid session status", err)
	}
	if !uc.Session.IsLoggedin() {
		return uc.WSBadRequest(app, requestMessage, "not logged in")
	}

	return nil
}

/*
sends to uc.Client a successful reply to the requestMessage with the data as payload
*/
func (uc *UsersConnection) SendReply(app *application.Application, requestMessage webmodel.WSMessage, data any) error {
	wsMessage, err := requestMessage.CreateReplyToRequestMessage("success", data)
	if err != nil {
		return uc.WSErrCreateMessage(app, err)
	}

	uc.Client.WriteMessage(wsMessage)
	app.InfoLog.Printf("send message %s to channel of client %p", helpers.ShortMessage(wsMessage), uc.Client)
	return nil
}

func (uc *UsersConnection) SendSuccessMessage(app *application.Application, messageType string, data any) error {
	wsMessage, err := webmodel.CreateJSONMessage(messageType, "success", data)
	if err != nil {
		return uc.WSErrCreateMessage(app, err)
	}

	uc.Client.WriteMessage(wsMessage)
	return nil
}

func (uc *UsersConnection) SendMessageToOtherClient(app *application.Application, recipient *wshub.Client, messageType string, data any) error {
	wsMessage, err := webmodel.CreateJSONMessage(messageType, "success", data)
	if err != nil {
		return uc.WSErrCreateMessage(app, err)
	}

	recipient.WriteMessage(wsMessage)
	return nil
}

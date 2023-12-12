package wsconnection

import (
	"encoding/json"
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/errorhandle"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

type UsersConnection struct {
	Session *session.Session
	Client  *chat.Client
}

// All functions of this package send an error message to the websocket connection given in 'currConnection' parameter,
// so it is not necessary to send an error message using these functions in a function of this package.

func (uc *UsersConnection) ErrHelper(app *application.Application, errMessage string, err error) error {
	errorhandle.WebSocketError(app, uc.Client, errMessage, err)
	return fmt.Errorf("%s: %w", errMessage, err)
}

func (uc *UsersConnection) ErrCreateMessage(app *application.Application, err error) error {
	return uc.ErrHelper(app, "creating message to websocket failed", err)
}

func (uc *UsersConnection) ErrMarshalJSON(app *application.Application, err error) error {
	return uc.ErrHelper(app, "Marshaling to JSON failed", err)
}

func (uc *UsersConnection) BadRequestHelper(app *application.Application, requestMessage webmodel.WSMessage, errMessage string) error {
	errorhandle.WebSocketBadRequest(app, uc.Client, requestMessage, errMessage)
	return errors.Join(webmodel.ErrWarning, errors.New(errMessage))
}

/*
checks the session status, changes it if necessary. Returns nil only if the session has Loggedin status,
otherwise sends an error message to the websocket connection ('conn') and returns an error
*/
func (uc *UsersConnection) CheckLoggedStatus(app *application.Application, requestMessage webmodel.WSMessage) error {
	_, err := uc.Session.Tidy(app)
	if err != nil {
		return uc.ErrHelper(app, "invalid session status", err)
	}
	if !uc.Session.IsLoggedin() {
		return uc.BadRequestHelper(app, requestMessage, "not logged in")
	}

	return nil
}

func (uc *UsersConnection) SendReply(app *application.Application, requestMessage webmodel.WSMessage, data any) error {
	message, err := requestMessage.CreateReplyToRequestMessage("success", data)
	if err != nil {
		return uc.ErrCreateMessage(app, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return uc.ErrMarshalJSON(app, err)
	}

	uc.Client.WriteMessage(wsMessage)
	app.InfoLog.Printf("send message %s to channel of client %p", helpers.ShortMessage(wsMessage), uc.Client)
	return nil
}

func (uc *UsersConnection) SendSuccessMessage(app *application.Application, messageType string, data any) error {
	message, err := webmodel.CreateMessage(messageType, "success", data)
	if err != nil {
		return uc.ErrCreateMessage(app, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return uc.ErrMarshalJSON(app, err)
	}

	uc.Client.WriteMessage(wsMessage)
	return nil
}

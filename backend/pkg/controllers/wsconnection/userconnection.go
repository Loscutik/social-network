package wsconnection

import (
	"encoding/json"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

type UsersConnection struct {
	Session *session.Session
	Client  *chat.Client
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
/*
sends to uc.Client a successful reply to the requestMessage with the data as payload 
*/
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

func (uc *UsersConnection) SendMessageToOtherClient(app *application.Application, recipient *chat.Client, messageType string, data any) error {
	message, err := webmodel.CreateMessage(messageType, "success", data)
	if err != nil {
		return uc.ErrCreateMessage(app, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return uc.ErrMarshalJSON(app, err)
	}

	recipient.WriteMessage(wsMessage)
	return nil
}
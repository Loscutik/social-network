package wsconnection

import (
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wshub"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

type UsersConnection struct {
	Session *session.Session
	Client  *wshub.Client
	Repliers WSmux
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

func (uc *UsersConnection) SendMessageToUser(app *application.Application, userID string, messageType string, data any) error {
    wsMessage, err := webmodel.CreateJSONMessage(messageType, "success", data)
    if err != nil {
        return uc.WSErrCreateMessage(app, err)
    }

    // Create a channel
    chanSentMarks := make(chan map[string]bool)

    // Start a goroutine so that SendMessageToUser is not blocked and it can run
    go func() {
        // Send the user ID to the channel and close it
        chanSentMarks <- map[string]bool{userID: false}
        close(chanSentMarks)
    }()

    app.Hub.SendMessageToUsers(wsMessage, chanSentMarks)

    return nil
}

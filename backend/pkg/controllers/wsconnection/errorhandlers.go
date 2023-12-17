package wsconnection

import (
	"errors"
	"fmt"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/errorhandle"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

func (uc *UsersConnection) ErrHelper(app *application.Application, errMessage string, err error) error {
	errorhandle.WebSocketError(app, uc.Client, errMessage, err)
	return fmt.Errorf("%s: %#v", errMessage, err)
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

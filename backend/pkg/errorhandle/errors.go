package errorhandle

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wshub"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

func NotFound(app *application.Application, w http.ResponseWriter, r *http.Request) {
	app.ErrLog.Output(2, fmt.Sprintf("wrong path: %s", r.URL.Path))
	http.NotFound(w, r)
}

func ServerError(app *application.Application, w http.ResponseWriter, r *http.Request, message string, err error) {
	app.ErrLog.Output(2, fmt.Sprintf("fail handling the page %s: %s. ERR: %v\nDebug Stack:  %s", r.URL.Path, message, err, debug.Stack()))
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

func ClientError(app *application.Application, w http.ResponseWriter, r *http.Request, errStatus int, logTexterr string) {
	app.ErrLog.Output(2, logTexterr)
	http.Error(w, "ERROR: "+http.StatusText(errStatus)+logTexterr, errStatus)
}

func BadRequestError(app *application.Application, w http.ResponseWriter, r *http.Request, logTexterr string) {
	ClientError(app, w, r, http.StatusBadRequest, logTexterr)
}

func MethodNotAllowed(app *application.Application, w http.ResponseWriter, r *http.Request, allowedMethods ...string) {
	if allowedMethods == nil {
		panic("no methods is given to func MethodNotAllowed")
	}
	allowdeString := allowedMethods[0]
	for i := 1; i < len(allowedMethods); i++ {
		allowdeString += ", " + allowedMethods[i]
	}

	w.Header().Set("Allow", allowdeString)
	ClientError(app, w, r, http.StatusMethodNotAllowed, fmt.Sprintf("using the method %s to go to a page %s", r.Method, r.URL))
}

func Forbidden(app *application.Application, w http.ResponseWriter, r *http.Request, reason string) {
	app.ErrLog.Output(2, fmt.Sprintf("access to '%s' was forbidden: '%s'", r.URL.Path, reason))

	w.WriteHeader(http.StatusForbidden) // Sets status code at 403
	w.Write([]byte("Forbiddent: Access denied"))
}

// WebSocketError sends to the front-end side websocket connection `conn` a message of  type 'ERROR'  with the Payload= `errmessage`. It also logs the `errmessage` and `err` to the app.ErrLog logger.
func WebSocketError(app *application.Application, client *wshub.Client, errmessage string, err error) {
	app.ErrLog.Output(2, fmt.Sprintf("websocket:: ERROR: %s: %v\nDebug Stack:  %s", errmessage, err, debug.Stack()))

	wsMessage, err := webmodel.CreateJSONMessage(webmodel.ERROR, "serverError", errmessage)
	if err != nil {
		errText := fmt.Sprintf("websocket:: can't create serverError WSmessage: %v", err)
		client.WriteMessage([]byte(errText))
		app.ErrLog.Output(2, fmt.Sprintf("%s\nDebug Stack:  %s", errText, debug.Stack()))
		return
	}
	client.WriteMessage(wsMessage)
}

// WebSocketBadRequest sends to the front-end side websocket connection `conn` a message of `messageType` with the result = "error" and Data= `messageText`. It also logs the messageText to the app.InfoLog logger.
func WebSocketBadRequest(app *application.Application, client *wshub.Client, messageRequest webmodel.WSMessage, messageText string) {
	app.InfoLog.Printf("websocket:: send reply '%s' to: '%s'\n", messageText, messageRequest.Type)

	wsMessage, err := messageRequest.CreateReplyToRequestMessage("error", messageText)
	if err != nil {
		errText := fmt.Sprintf("websocket:: can't create BadRequest WSmessage to '%s': %v", messageRequest.Type, err)
		client.WriteMessage([]byte(errText))
		app.ErrLog.Output(2, fmt.Sprintf("%s\nDebug Stack:  %s", errText, debug.Stack()))
		return
	}
	client.WriteMessage(wsMessage)
}

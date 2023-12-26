package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/application"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/chat"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/controllers/wsconnection"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/errorhandle"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/session"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/webmodel"
)

var connectedClients = make(map[string]*websocket.Conn) // list of active clients
/*
func WebsocketConnectionHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Retrieve user information (userID) from the request context (this is given to the req context in the middleware)
		userID, ok := r.Context().Value("userID").(string) // ok -> boolean true if userID string was found in the context
		if !ok {
			log.Println("Error getting userID from context (check middleware)")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}

		// upgrade web connection to use websocket
		connection, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}
		defer connection.Close()

		// Add user to connectedClients map of (userID and *websocket.Conn)
		connectedClients[userID] = connection

		for {
			messageType, payload, err := connection.ReadMessage() // read message
			if err != nil {
				log.Println(err)
				delete(connectedClients, userID)
				return
			}

			if messageType == websocket.TextMessage {
				var msg models.Message
				if err := json.Unmarshal(payload, &msg); err != nil {
					log.Println(err)
					return
				}
				handleWebsocketMessage(connection, msg) // decide on what to do with the websocket message
			}
		}
	})
}
func handleWebsocketMessage(conn *websocket.Conn, msg models.Message) {
	switch msg.MessageType {
	case "msg":
		handleChatMessage(conn, msg)
	case "login":
		handleLoginAction(conn, msg)
	case "logout":
		handleLogoutAction(conn, msg)
	default:
		fmt.Println("Unsupported messageType in websocket connection:", msg.MessageType)
	}
}


func handleChatMessage(conn *websocket.Conn, msg models.Message) {
	// Check if the message is intended for a specific user
	recipient, found := connectedClients[msg.ReceiverID]
	if !found {
		log.Println("Recipient not found in connectedClients")
		return
	}

	// Forward the message to the recipient to frontend ws.js
	err := recipient.WriteJSON(msg)
	if err != nil {
		log.Println("Error forwarding message to recipient:", err)
		return
	}
}

func handleLoginAction(conn *websocket.Conn, msg models.Message) {
	// once user has logged in, add user to connectedClients map
}

func handleLogoutAction(conn *websocket.Conn, msg models.Message) {
	// remove user from connectedClients map when they clicked log out
}
*/

// IndexWs handles websocket requests from the main page. URL: /ws
func IndexWs(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error

		sess, ok := r.Context().Value(CTX_USER).(*session.Session)
		if !ok {
			app.ErrLog.Println("error getting session from request context")
			//w.Header().Add("Access-Control-Allow-Origin", "*")
			errorhandle.Forbidden(app, w, r)
			return
		}

		if !sess.IsLoggedin() {
			app.ErrLog.Println("unauthorized session in request context")
			//w.Header().Add("Access-Control-Allow-Origin", "*") //TODO check it (the row is in middlware)
			errorhandle.Forbidden(app, w, r)
			return
		}
		fmt.Printf("IndexWs runs with session: %s\n", sess)

		conn, err := app.Upgrader.Upgrade(w, r, nil)
		if err != nil {
			errorhandle.ServerError(app, w, r, "Upgrade failed:", err)
			return
		}
		app.InfoLog.Printf("connection %p to '%s' is upgraded to the WebSocket protocol", conn, r.URL.Path)
		// the connection will be closed in WritePump or ReadPump functions

		currentConnection := &wsconnection.UsersConnection{
			Session: sess,
			Client:  chat.NewClient(app.Hub, sess.User.ID, sess.User.UserName, conn, nil, nil),
		}

		if currentConnection.Session.IsLoggedin() {
			err = controllers.SendOnlineUsers(app, currentConnection)
			if err != nil && !errors.Is(err, webmodel.ErrWarning) {
				logErrorAndCloseConn(app, conn, "send online users list failed", err)
				return
			}
		}
		app.InfoLog.Printf("registered new client: %s", currentConnection.Client)

		go currentConnection.WritePump(app)

		err = sendSession(app, currentConnection)
		if err != nil && !errors.Is(err, webmodel.ErrWarning) {
			logErrorAndCloseConn(app, conn, "send session failed", err)
			return
		}

		//(online changes)
		if currentConnection.Session.IsLoggedin() {
			err = controllers.SendOnlineUsers(app, currentConnection)
			if err != nil && !errors.Is(err, webmodel.ErrWarning) {
				logErrorAndCloseConn(app, conn, "send online users list failed", err)
				return
			}
		}

		go currentConnection.ReadPump(app, w)
	}
}

func sendSession(app *application.Application, currConn *wsconnection.UsersConnection) error {
	return currConn.SendSuccessMessage(app, webmodel.CurrentSession, currConn.Session)
}

func logErrorAndCloseConn(app *application.Application, conn *websocket.Conn, errMessage string, err error) {
	app.ErrLog.Printf("%s: %v", errMessage, err)

	err = conn.Close()
	if err != nil {
		app.ErrLog.Printf("error closing connection: %v", err)
	}
}

func CreateChat(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// create chat and join current user to it
		// send message to correspondent online user(s) "chatStaretd {chatID (G<groupID>||P<chatID>), currentUserID}"
		// go readPump
		// go WritePump
	}
}

func JoinChat(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// create client and register it to the hub
		// send message to the room {"userJoinChat" userID}
		// go readPump
		// go WritePump
	}
}

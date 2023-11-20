package handlers

import (
	"net/http"
	"log"
	"fmt"
	"encoding/json"
	"github.com/gorilla/websocket"

	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
}

var connectedClients = make(map[string]*websocket.Conn) //list of active clients

func WebsocketConnectionHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Retrieve user information (userID) from the request context (this is given to the req context in the middleware)
		userID, ok := r.Context().Value("userID").(string) //ok -> boolean true if userID string was found in the context
		if !ok {
			log.Println("Error getting userID from context (check middleware)")
			w.Header().Add("Access-Control-Allow-Origin", "*")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		
		//upgrade web connection to use websocket
		connection, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}
		defer connection.Close()
		
		for {
			messageType, payload, err := connection.ReadMessage() //read message
			if err != nil {
				log.Println(err)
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
}

func handleLoginAction(conn *websocket.Conn, msg models.Message) {
	//once user has logged in, add user to connectedClients map
}

func handleLogoutAction(conn *websocket.Conn, msg models.Message) {
	//remove user from connectedClients map when they clicked log out
}
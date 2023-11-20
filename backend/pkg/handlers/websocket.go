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

func WebsocketConnectionHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//upgrade web connection to use websocket
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}
		defer conn.Close()

		for {
			messageType, payload, err := conn.ReadMessage() //read message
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
                handleWebsocketMessage(conn, msg) // decide on what to do with the websocket message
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
}

func handleLogoutAction(conn *websocket.Conn, msg models.Message) {
}
package chat

import (
	"encoding/json"
	"fmt"
)

const (
	UNIVERSAL_ROOM = "UniversalRoom"
)

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered rooms.
	rooms   *SafeRoomsMap
	uniRoom *Room

	// Inbound messages from a client.
	broadcast chan *message

	sendToListOfUsers chan *messageToListOfUsers

	// clientRegister requests from the clients.
	clientRegister chan *Client

	// Unregister requests from clients.
	clientUnregister chan *Client

	roomRegister   chan *Room
	roomUnregister chan *Room

	// OnlineUsersRequest chan *Client
}

func NewHub() *Hub {
	hub := &Hub{
		broadcast:         make(chan *message),
		sendToListOfUsers: make(chan *messageToListOfUsers),
		rooms:             NewSafeRoomsMap(),
		clientRegister:    make(chan *Client),
		clientUnregister:  make(chan *Client),
		roomRegister:      make(chan *Room),
		roomUnregister:    make(chan *Room),
		// OnlineUsersRequest: make(chan *Client),
	}
	uniRoom := createRoom(hub, UNIVERSAL_ROOM, "universal")
	hub.rooms.Set("universal", uniRoom)
	hub.uniRoom = uniRoom

	return hub
}

type message struct {
	content json.RawMessage
	room    *Room
}

type messageToListOfUsers struct {
	content json.RawMessage
	usersID []string
}

func (h *Hub) Run() {
	for { // TODO does it need to use locking here? (the other hub methods use locking)
		select {
		case room := <-h.roomRegister:
			if !h.IsThereRoom(room) {
				h.rooms.Set(room.ID, room)
				room.Registered <- struct{}{}
			} else {
				fmt.Printf("room %s is already registered", room.Name)
			}

			room.Registered <- struct{}{}
		case room := <-h.roomUnregister:
			if h.IsThereRoom(room) {
				h.rooms.Delete(room.ID)
			}

		case client := <-h.clientRegister:
			if h.IsThereRoom(client.Room) {
				if !client.Room.isThereClient(client) {
					client.Room.Clients.Set(client.UserID, client)
				} else {
					fmt.Printf("client for user %s in room %s is already registered", client.UserName, client.Room.Name)
				}

				client.Registered <- struct{}{}
			}

		case client := <-h.clientUnregister:
			if h.IsThereRoom(client.Room) {
				if client.Room.isThereClient(client) {
					client.Room.DeleteClient(client)
					// TODO: if client.Room.Clients.Len() != 0 send a message fmt.Sprintf("user %s left the chat", client.UserName)
				}

				if client.Room.Clients.Len() == 0 {
					h.rooms.Delete(client.Room.ID)
				}
			}

		case message := <-h.broadcast:
			// h.rooms.Lock()
			if h.IsThereRoom(message.room) {
				for _, client := range message.room.Clients.items {
					select {
					case client.ReceivedMessages <- message.content:
					default:
						// If the client's send buffer is full, then the hub assumes that the client is dead or stuck.
						// In this case, the hub unregisters the client.
						close(client.ReceivedMessages)
						message.room.DeleteClient(client)
					}
				}
				if message.room.Clients.Len() == 0 {
					h.rooms.Delete(message.room.ID)
				}
			}
		case message := <-h.sendToListOfUsers:
			// h.rooms.Lock()
			for _, userID := range message.usersID {
				if client, ok := h.uniRoom.Clients.Get(userID); ok {
					select {
					case client.ReceivedMessages <- message.content:
					default:
						// If the client's send buffer is full, then the hub assumes that the client is dead or stuck.
						// In this case, the hub unregisters the client.
						close(client.ReceivedMessages)
						h.uniRoom.DeleteClient(client)
					}
				}
			}
			// h.rooms.Unlock()
			// case client := <-h.OnlineUsersRequest:

		}
	}
}

type MapID map[string]*Client

func (m MapID) CheckID(userID string) bool {
	_, ok := m[userID]
	return ok
}

// RegisterRoomToHub registers the room to its hub
func (h *Hub) RegisterRoomToHub(r *Room) {
	h.roomRegister <- r
}

// UnRegisterRoomToHub removes the room from its hub
func (h *Hub) UnRegisterRoomFromHub(r *Room) {
	h.roomUnregister <- r
}

// RegisterClientToHub registers the client to its hub
func (h *Hub) RegisterClientToHub(c *Client) {
	h.clientRegister <- c
}

// UnRegisterClientToHub removes the client from its hub
func (h *Hub) UnRegisterClientFromHub(c *Client) {
	h.clientUnregister <- c
}

func (h *Hub) GetOnlineUsers() MapID {
	usersID := make(MapID, h.uniRoom.Clients.Len())
	h.uniRoom.Clients.RLock()
	defer h.uniRoom.Clients.RUnlock()
	for userID, client := range h.uniRoom.Clients.items {
		if userID != "" {
			usersID[userID] = client
		}
	}

	return usersID
}

func (h *Hub) IsUserOnline(userID string) bool {
	h.rooms.RLock()
	defer h.rooms.RUnlock()
	_, ok := h.uniRoom.Clients.Get(userID)
	return ok
}

func (h *Hub) GetUsersClient(userID string) (*Client, bool) { // todo get rid of this
	h.rooms.RLock()
	defer h.rooms.RUnlock()
	h.uniRoom.Clients.RLock()
	defer h.uniRoom.Clients.RUnlock()
	for clientUserID, client := range h.uniRoom.Clients.items {
		if clientUserID == userID {
			return client, true
		}
	}
	return nil, false
}

func (h *Hub) IsThereRoom(room *Room) bool {
	h.rooms.RLock()
	defer h.rooms.RUnlock()
	_, ok := h.rooms.items[room.ID]
	return ok
}

func (h *Hub) BroadcastMessageInRoom(content json.RawMessage, room *Room) {
	message := &message{
		content: content,
		room:    room,
	}

	h.broadcast <- message
}

func (h *Hub) SendMessageToUsers(content json.RawMessage, usersID []string) {
	message := &messageToListOfUsers{
		content: content,
		usersID:    usersID,
	}

	h.sendToListOfUsers <- message
}

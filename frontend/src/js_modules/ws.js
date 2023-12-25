import { ref } from "vue";
import {wsResponseRouter} from "./ws_router";
import { payloadModel } from "./models/payloadModel";
class Socket {
    constructor() {
        this.connection = new WebSocket('ws://temp'); // to prevent some errors in components
        this.loaded = ref(false)
    }
    launchWebsocket() {
        this.connection = new WebSocket('ws://localhost:8000/websocket');

        this.connection.onopen = function (event) {
            console.log('WebSocket connection opened:', event);
            this.loaded = true
        };
        
        this.connection.onmessage = this.handleMessages
        
        this.connection.onclose = function (event) {
            console.log('WebSocket connection closed:', event);
        };
        this.connection.onerror = function (event) {
            console.log('WebSocket error:', event);
        };
    }
    handleMessages = (event) => {
        //Split by delimiter and remove any empty string in array with filter
        const rawMessages = event.data.split("\n").filter(Boolean);
        // Parse each message
        rawMessages.forEach(rawMessage => {
            try {
                const message = JSON.parse(rawMessage);
                this.emit(message.type, message.payload);
            } catch (error) {
                console.error("Unable to parse JSON string:", error);
            }
        });
    }
    emit(event, data) {
        console.log("Type: ",event," Payload:", data)
        if (data.result == "success") {
          wsResponseRouter[event](data); // routes the data to a handler based on the event
        } else {
            throw new Error("Failed to complete operation: ", data.data)
        }
    }
    closeWebsocket() {
        this.connection.close()
    }
    request(type, payload) { // handles the websocket message and converts to json as well
        const init = JSON.stringify(new payloadModel(type, payload));
        this.connection.send(init);
    }
}

const ws = new Socket()

console.log(ws.connection.readyState)

export default ws







// old onmessage

/* function (event) {
    console.log(event.data)
    const message = JSON.parse(event.data);
    // Handle different types of messages (msg, login, logout) here
    switch (message.messageType) {
        case 'msg':
            handleChatMessage(message);
            break;
        case 'login':
            handleLoginAction(message);
            break;
        case 'logout':
            handleLogoutAction(message);
            break;
        default:
            console.log('Unsupported messageType received:', message.messageType);
    }
}; */


// old chat message functions

/* function handleChatMessage(message) { //dealing with message coming in from the backend
    // Handle the chat message on the frontend (aka display it!)
    const body = message.body;
    const sender = message.sender;
    const recipient = message.recipient;
    const messageType = message.messageType;
}

function sendChatMessage() {
    const message = {
        body: body,
        sender: "userID_of_sender",
        recipient: recipient,
        messageType: "msg",
    };

    ws.send(JSON.stringify(message));
}

function handleLoginAction(message) {
    // Handle the login action on the frontend
    console.log('Received login action:', message);
}

function handleLogoutAction(message) {
    // Handle the logout action on the frontend
    console.log('Received logout action:', message);
} */
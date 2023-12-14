
class Socket {
    constructor() {
        this.connection
    }
    launchWebsocket() {
        this.connection = new WebSocket('ws://localhost:8000/websocket');

        this.connection.onopen = function (event) {
            console.log('WebSocket connection opened:', event);
        };
        
        this.connection.onmessage = function (event) {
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
        };
        
        this.connection.onclose = function (event) {
            //might need to remove user from connectedClients list in backend when this happens (maybe when user closes chat window?)
            console.log('WebSocket connection closed:', event);
        };

        this.connection.onerror = function (event) {
            //might need to remove user from connectedClients list in backend when this happens (maybe when user closes chat window?)
            console.log('WebSocket error:', event);
        };
    }
    closeWebsocket() {
        this.connection.close()
    }
}

export const ws = new Socket



function handleChatMessage(message) { //dealing with message coming in from the backend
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
}

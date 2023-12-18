<template>
    <div class="fixed right-10 bottom-20">
      <!-- Your chat UI goes here -->
      <!-- Example: Input field and button for sending a chat message -->
      <input v-model="messageBody" placeholder="Type your message..." />
      <button @click="sendMessage">Send</button>
    </div>
  </template>
  
  <script>
  import ws from '../js_modules/ws';
  export default {
    data() {
      return {
        messageBody: "", // Vue data property to store the message body
      };
    },
    methods: {
      sendMessage() {
        const recipient = "userID_of_recipient"; // Replace with the actual recipient's user ID
        this.sendChatMessage(this.messageBody, recipient);
  
        // Optionally, clear the input field after sending the message
        this.messageBody = "";
      },
  
      // Example function to send a chat message from the frontend
      sendChatMessage(body, recipient) {
        const message = {
          body: body,
          sender: "userID_of_sender", // Replace with the actual sender's user ID
          recipient: recipient,
          messageType: "msg",
        };
  
        // Assuming you have a WebSocket connection stored in a variable named "ws"
        ws.connection.send(JSON.stringify(message));
      },
    },
  };
  </script>
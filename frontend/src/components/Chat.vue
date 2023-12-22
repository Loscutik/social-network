<script>
import ws from '../js_modules/ws';

export default {
  data() {
    return {
      messageBody: "", // Vue data property to store the message body
      messages: [], // Array to store chat messages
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

      // Update the messages array with the sent message
      this.messages.push(message);
    },

    // Function to determine the message class based on sender
    messageClass(sender) {
      return sender === "userID_of_sender" ? "mb-2 text-left" : "mb-2 text-right";
    },

    closeChat() {
      this.$emit('close-chat');
    },
  },
};
</script>

<template>
  <div v-show="isChatOpen" class="hidden fixed bottom-16 right-4 w-96">
    <div class="bg-white shadow-md rounded-lg max-w-lg w-full">
      <div class="p-4 border-b bg-blue-500 text-white rounded-t-lg flex justify-between items-center">
        <p class="text-lg font-semibold">Admin Bot</p>
        <button @click="closeChat" class="text-gray-300 hover:text-gray-400 focus:outline-none focus:text-gray-400">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
          </svg>
        </button>
      </div>
      <div id="chatbox" class="p-4 h-80 overflow-y-auto">
        <!-- Chat messages will be displayed here -->
        <div v-for="(message, index) in messages" :key="index" :class="messageClass(message.sender)">
          <p class="rounded-lg py-2 px-4 inline-block">{{ message.body }}</p>
        </div>
      </div>
      <div class="p-4 border-t flex">
        <label for="user-input" class="sr-only">Your message</label>
        <input v-model="messageBody" @keyup.enter="sendMessage" id="user-input" type="text" placeholder="Type a message" class="w-full px-3 py-2 border rounded-l-md focus:outline-none focus:ring-2 focus:ring-blue-500">
        <button @click="sendMessage" class="bg-blue-500 text-white px-4 py-2 rounded-r-md hover:bg-blue-600 transition duration-300">Send</button>
      </div>
    </div>
  </div>
</template>
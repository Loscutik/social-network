<script>
import ws from '../../js_modules/ws';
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

    openChatWindow() {
      this.$emit('open-chat');
    },
  },
};
</script>

<template>
  <div class="fixed bottom-3 right-20 flex flex-col h-400">
    <!-- Top Area -->
    <div class="flex items-center justify-between rounded bg-blue-500 px-4 py-2 text-white">
      <span class="text-lg font-semibold">Receiver's Name</span>
      <button class="text-xl font-bold" @click="openChatWindow">X</button>
    </div>

    <!-- Center Area for messages -->
    <div class="flex-1 overflow-y-scroll p-5 bg-gray-200">
      <!-- Messages go here -->
      <div v-for="(message, index) in messages" :key="index" :class="messageClass(message.sender)">
        <strong>{{ message.sender }}:</strong> {{ message.body }}
      </div>
    </div>

    <!-- Input Box and Send Button -->
    <div class="bg-gray-100 flex items-center justify-between rounded p-4">
      <input v-model="messageBody" class="flex-1 rounded border p-2" placeholder="Type your message..." />
      <button @click="sendMessage" class="ml-2 bg-blue-500 px-4 py-2 text-white">Send</button>
    </div>
  </div>
</template>
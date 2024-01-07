import { ref } from "vue";
import ws from "../ws";

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  chats: [],
  messages: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.value.isChatOpen = !chatComponent.value.isChatOpen;
  },
  getChatList(userID) { //directed to ws_response_router.js
    ws.request("getChatList", userID);
  },
  renderChatList(payload) { //recieves data from ReplyGetChatList
    this.chatList = payload.data;
  },
  openSpecificChat(userID, recipientID) {
    ws.request("openSpecificChat", userID, recipientID)
  }
});

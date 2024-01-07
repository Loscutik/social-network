import { ref } from "vue";
import ws from "../ws";

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  chats: [],
  messages: [],
  isChatOpen: false,
  openChatWindow(userID, recipientID) {
    chatComponent.value.isChatOpen = !chatComponent.value.isChatOpen;
    if (chatComponent.value.isChatOpen) { //if chat is being opened, then run a function
      chatComponent.value.OpenPrivateChat(userID, recipientID);
    }
  },
  openSpecificChat(userID, recipientID) {
    ws.request("openPrivateChat", userID, recipientID)
  },
  getChatList(userID) { //directed to ws_response_router.js
    ws.request("getChatList", userID);
  },
  renderChatList(payload) { //receives data from ReplyGetChatList
    this.chatList = payload.data;
  },
});

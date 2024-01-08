import { ref } from "vue";
import ws from "../ws";

export const chatComponent = ref({
  chatList: [], //list of users in the friends list
  chats: [],
  messages: [],
  isChatOpen: false,
  openChatWindow(userID, recipientID) {
    console.log("before", this.isChatOpen)
    this.isChatOpen = !this.isChatOpen;
    console.log("after", this.isChatOpen)
    //if (chatComponent.value.isChatOpen) {
    //  chatComponent.value.OpenPrivateChat(userID, recipientID);
    //}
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

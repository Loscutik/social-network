import { ref } from "vue";
import ws from "../ws";

export const chatComponent = ref({
  chatList: [],
  chats: [],
  messages: [],
  isChatOpen: false,
  openChatWindow() {
    chatComponent.value.isChatOpen = !chatComponent.value.isChatOpen;
  },
  getChatList(userID) {
    ws.request("getChatList", userID);
  },
  renderChatList(payload) {
    console.log("renderChatList payload: ", payload.data)
    this.chatList = payload.data;
  }
});
